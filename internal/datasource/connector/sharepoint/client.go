package sharepoint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/utils"
)

const (
	userAgent       = "GsKnora-SharePoint-Connector/1.0"
	apiTimeout      = 30 * time.Second
	downloadTimeout = 120 * time.Second

	// maxAttempts is the initial request plus two retries.
	maxAttempts = 3
	// maxRetryAfter bounds an honoured Retry-After; anything longer aborts the run.
	maxRetryAfter = 60 * time.Second

	listingJSONLimit = int64(32 << 20)
	smallJSONLimit   = int64(1 << 20)

	// pageSize is the $top used for folder listings.
	pageSize = 200
	// maxPages bounds every paginated listing so a looping nextLink cannot
	// spin forever.
	maxPages = 1000
	// maxSites bounds the libraries picker on very large tenants.
	maxSites = 500
)

var (
	// graphBaseURL and loginBaseURL are fixed Microsoft endpoints; tests
	// point them at local fakes. They are never taken from user input.
	graphBaseURL = "https://graph.microsoft.com/v1.0"
	loginBaseURL = "https://login.microsoftonline.com"

	errRetryAfterTooLong = errors.New("microsoft graph asked to retry after more than 60 seconds")
	errInvalidResponse   = errors.New("microsoft graph returned an unexpected response")
	errSSRFBlocked       = errors.New("sharepoint download URL was blocked by the SSRF policy")
	errTooLarge          = errors.New("sharepoint file exceeds the size limit")
	errEmptyFile         = errors.New("sharepoint file is empty")
	errSourceChanged     = errors.New("sharepoint file changed while it was being fetched")

	// sleep performs every backoff wait; tests replace it to avoid real waits.
	sleep = sleepCtx
)

// client talks to Microsoft Graph for one tenant. Graph requests carry the
// bearer token; pre-authenticated download URLs are fetched without it.
type client struct {
	cfg   config
	api   *http.Client
	files *http.Client

	mu          sync.Mutex
	token       string
	tokenExpiry time.Time
}

func newClient(cfg config) *client {
	return &client{
		cfg:   cfg,
		api:   datasource.NewConnectorHTTPClient(apiTimeout),
		files: datasource.NewConnectorHTTPClient(downloadTimeout),
	}
}

// httpError reports a non-success status. Op is a fixed label, never a URL,
// path or response body, so the message is safe to surface.
type httpError struct {
	Op         string
	Status     int
	retryAfter string
}

func (e *httpError) Error() string { return fmt.Sprintf("sharepoint %s: HTTP %d", e.Op, e.Status) }
func (e *httpError) Unwrap() error { return datasource.ErrFetchFailed }

// statusOf returns the HTTP status carried by err, or 0.
func statusOf(err error) int {
	var statusErr *httpError
	if errors.As(err, &statusErr) {
		return statusErr.Status
	}
	return 0
}

// transportError hides the request URL (a *url.Error would echo a signed
// download link) while remembering whether a retry is worthwhile.
type transportError struct {
	Op        string
	transient bool
}

func (e *transportError) Error() string { return "sharepoint " + e.Op + ": request failed" }
func (e *transportError) Unwrap() error { return datasource.ErrFetchFailed }

func invalidResponse(op string) error {
	return fmt.Errorf("%w: sharepoint %s: %w", datasource.ErrFetchFailed, op, errInvalidResponse)
}

func isTransientNetworkError(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var opErr *net.OpError
	return errors.As(err, &opErr) && opErr.Op == "dial"
}

func retryableStatus(status int) bool {
	return status == http.StatusTooManyRequests || status == http.StatusBadGateway ||
		status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout
}

func backoff(attempt int) time.Duration {
	return time.Second << attempt
}

// retryAfter parses a Retry-After header (delta seconds or HTTP date). Values
// above maxRetryAfter are run-fatal.
func retryAfter(value string, now time.Time) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	if strings.Trim(value, "0123456789") == "" {
		seconds, err := strconv.ParseInt(value, 10, 64)
		if err != nil || seconds > int64(maxRetryAfter/time.Second) {
			return 0, errRetryAfterTooLong
		}
		return time.Duration(seconds) * time.Second, nil
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0, nil
	}
	if wait := date.Sub(now); wait > maxRetryAfter {
		return 0, errRetryAfterTooLong
	} else if wait > 0 {
		return wait, nil
	}
	return 0, nil
}

// classify decides whether err is worth retrying and how long to wait.
func classify(err error, attempt int) (time.Duration, bool, error) {
	var statusErr *httpError
	var netErr *transportError
	switch {
	case errors.As(err, &statusErr):
		if !retryableStatus(statusErr.Status) {
			return 0, false, err
		}
		wait, raErr := retryAfter(statusErr.retryAfter, time.Now())
		if raErr != nil {
			return 0, false, fmt.Errorf("%w: %w", statusErr, raErr)
		}
		return max(backoff(attempt), wait), true, err
	case errors.As(err, &netErr):
		return backoff(attempt), netErr.transient, err
	default:
		return 0, false, err
	}
}

func (c *client) transport(ctx context.Context, op string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, utils.ErrSSRFRedirectBlocked) {
		return fmt.Errorf("%w: %w", datasource.ErrFetchFailed, errSSRFBlocked)
	}
	return &transportError{Op: op, transient: isTransientNetworkError(err)}
}

// tokenResponse is the body of the Entra ID token endpoint.
type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
}

// accessToken returns a cached app-only token, fetching a new one when it is
// missing, about to expire or force is set (after a 401).
func (c *client) accessToken(ctx context.Context, force bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !force && c.token != "" && time.Now().Before(c.tokenExpiry) {
		return c.token, nil
	}
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {c.cfg.clientID},
		"client_secret": {c.cfg.clientSecret},
		"scope":         {"https://graph.microsoft.com/.default"},
	}
	endpoint := loginBaseURL + "/" + url.PathEscape(c.cfg.tenantID) + "/oauth2/v2.0/token"
	var tok tokenResponse
	for attempt := 0; ; attempt++ {
		err := c.fetchToken(ctx, endpoint, form, &tok)
		if err == nil {
			break
		}
		delay, retry, err := classify(err, attempt)
		if !retry || attempt == maxAttempts-1 {
			if status := statusOf(err); status == http.StatusBadRequest || status == http.StatusUnauthorized {
				return "", fmt.Errorf("%w: %w", datasource.ErrInvalidCredentials, err)
			}
			return "", err
		}
		if err := sleep(ctx, delay); err != nil {
			return "", err
		}
	}
	if tok.AccessToken == "" {
		return "", invalidResponse("token")
	}
	lifetime := time.Duration(tok.ExpiresIn) * time.Second
	if lifetime <= 0 {
		lifetime = 10 * time.Minute
	}
	// Refresh five minutes early so a long folder walk never uses a token
	// that expires mid-request.
	c.token = tok.AccessToken
	c.tokenExpiry = time.Now().Add(max(lifetime-5*time.Minute, time.Minute))
	return c.token, nil
}

func (c *client) fetchToken(ctx context.Context, endpoint string, form url.Values, out *tokenResponse) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return invalidResponse("token")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.api.Do(req)
	if err != nil {
		return c.transport(ctx, "token", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return &httpError{Op: "token", Status: resp.StatusCode, retryAfter: resp.Header.Get("Retry-After")}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, smallJSONLimit+1))
	if err != nil {
		return c.transport(ctx, "token", err)
	}
	if int64(len(body)) > smallJSONLimit || json.Unmarshal(body, out) != nil {
		return invalidResponse("token")
	}
	return nil
}

// graphGet performs an authenticated GET on a Graph URL with retries on
// throttling, upstream 5xx and transient network errors, and one token
// refresh on 401.
func (c *client) graphGet(ctx context.Context, target, op string, limit int64, out any) error {
	if !strings.HasPrefix(target, graphBaseURL+"/") {
		// A nextLink pointing elsewhere would leak the bearer token.
		return invalidResponse(op)
	}
	refreshed := false
	for attempt := 0; ; attempt++ {
		token, err := c.accessToken(ctx, false)
		if err != nil {
			return err
		}
		body, err := c.once(ctx, c.api, target, op, token, limit)
		if err == nil {
			if json.Unmarshal(body, out) != nil {
				return invalidResponse(op)
			}
			return nil
		}
		if statusOf(err) == http.StatusUnauthorized && !refreshed {
			refreshed = true
			if _, err := c.accessToken(ctx, true); err != nil {
				return err
			}
			continue
		}
		delay, retry, err := classify(err, attempt)
		if !retry || attempt >= maxAttempts-1 {
			return err
		}
		if err := sleep(ctx, delay); err != nil {
			return err
		}
	}
}

// once performs a single GET. An empty token sends no Authorization header.
func (c *client) once(
	ctx context.Context, httpClient *http.Client, target, op, token string, limit int64,
) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, invalidResponse(op)
	}
	req.Header.Set("User-Agent", userAgent)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, c.transport(ctx, op, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, &httpError{Op: op, Status: resp.StatusCode, retryAfter: resp.Header.Get("Retry-After")}
	}
	if token == "" && resp.ContentLength > limit {
		return nil, errTooLarge
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, c.transport(ctx, op, err)
	}
	if int64(len(body)) > limit {
		if token != "" {
			return nil, invalidResponse(op)
		}
		return nil, errTooLarge
	}
	return body, nil
}

// credentialError maps 401/403 on tenant-level endpoints to
// ErrInvalidCredentials. Folder-level 403s are scoping problems and are left
// to the connector.
func credentialError(err error) error {
	if status := statusOf(err); status == http.StatusUnauthorized || status == http.StatusForbidden {
		return fmt.Errorf("%w: %w (the application needs the Sites.Read.All application permission "+
			"with admin consent)", datasource.ErrInvalidCredentials, err)
	}
	return err
}

// page is the envelope of every Graph collection response.
type page[T any] struct {
	Value    []T    `json:"value"`
	NextLink string `json:"@odata.nextLink"`
}

// listAll follows @odata.nextLink until the collection ends, the cap is
// reached or maxPages pages were read.
func listAll[T any](ctx context.Context, c *client, target, op string, capItems int) ([]T, error) {
	var out []T
	for range maxPages {
		var p page[T]
		if err := c.graphGet(ctx, target, op, listingJSONLimit, &p); err != nil {
			return nil, err
		}
		if p.Value == nil {
			return nil, invalidResponse(op)
		}
		out = append(out, p.Value...)
		if p.NextLink == "" || (capItems > 0 && len(out) >= capItems) {
			return out, nil
		}
		target = p.NextLink
	}
	return nil, invalidResponse(op)
}

// ping obtains a token and lists one site, which proves both the secret and
// the Sites.Read.All consent.
func (c *client) ping(ctx context.Context) error {
	var p page[site]
	err := c.graphGet(ctx, graphBaseURL+"/sites?search=*&$top=1&$select=id", "sites", smallJSONLimit, &p)
	if err != nil {
		return credentialError(err)
	}
	if p.Value == nil {
		return invalidResponse("sites")
	}
	return nil
}

func (c *client) listSites(ctx context.Context) ([]site, error) {
	target := graphBaseURL + "/sites?search=*&$select=id,name,displayName,webUrl"
	sites, err := listAll[site](ctx, c, target, "sites", maxSites)
	if err != nil {
		return nil, credentialError(err)
	}
	return sites, nil
}

func (c *client) listSiteDrives(ctx context.Context, siteID string) ([]drive, error) {
	target := graphBaseURL + "/sites/" + url.PathEscape(siteID) + "/drives?$select=id,name,driveType,webUrl"
	return listAll[drive](ctx, c, target, "drives", 0)
}

func (c *client) getDrive(ctx context.Context, driveID string) (drive, error) {
	var d drive
	target := graphBaseURL + "/drives/" + url.PathEscape(driveID) + "?$select=id,name,driveType,webUrl"
	if err := c.graphGet(ctx, target, "drive", smallJSONLimit, &d); err != nil {
		return drive{}, err
	}
	if d.ID == "" {
		return drive{}, invalidResponse("drive")
	}
	return d, nil
}

// childrenURL addresses a folder by path: the root uses /root/children,
// anything else /root:/<escaped segments>:/children.
func childrenURL(driveID, p string) string {
	base := graphBaseURL + "/drives/" + url.PathEscape(driveID) + "/root"
	query := "?$top=" + strconv.Itoa(pageSize)
	if p == "/" {
		return base + "/children" + query
	}
	segments := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return base + ":/" + strings.Join(segments, "/") + ":/children" + query
}

// listChildren returns one folder level. Non-2xx statuses come back as
// *httpError so the connector can tell 403/404 apart. No $select is sent so
// file items keep their pre-authenticated download URL.
func (c *client) listChildren(ctx context.Context, driveID, p string) ([]driveItem, error) {
	return listAll[driveItem](ctx, c, childrenURL(driveID, p), "children", 0)
}

// validDownloadURL accepts absolute https URLs without userinfo.
func validDownloadURL(link string) bool {
	u, err := url.Parse(link)
	return err == nil && (u.Scheme == "https" || (allowHTTPDownloads && u.Scheme == "http")) &&
		u.Hostname() != "" && u.User == nil
}

// allowHTTPDownloads lets tests serve downloads from plain httptest servers.
var allowHTTPDownloads = false

// download fetches a pre-authenticated URL without credentials. The body
// must be exactly expectedSize bytes and at most limit bytes.
func (c *client) download(ctx context.Context, link string, expectedSize, limit int64) ([]byte, error) {
	if !validDownloadURL(link) {
		return nil, invalidResponse("download")
	}
	if err := utils.ValidateURLForSSRF(link); err != nil {
		return nil, fmt.Errorf("%w: %w", datasource.ErrFetchFailed, errSSRFBlocked)
	}
	var body []byte
	for attempt := 0; ; attempt++ {
		var err error
		body, err = c.once(ctx, c.files, link, "download", "", limit)
		if err == nil {
			break
		}
		delay, retry, err := classify(err, attempt)
		if !retry || attempt == maxAttempts-1 {
			return nil, err
		}
		if err := sleep(ctx, delay); err != nil {
			return nil, err
		}
	}
	if len(body) == 0 {
		return nil, errEmptyFile
	}
	if int64(len(body)) != expectedSize {
		return nil, errSourceChanged
	}
	return body, nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
