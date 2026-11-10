package gdrive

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

	"github.com/golang-jwt/jwt/v5"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/utils"
)

const (
	userAgent       = "GsKnora-GoogleDrive-Connector/1.0"
	apiTimeout      = 30 * time.Second
	downloadTimeout = 120 * time.Second

	// maxAttempts is the initial request plus two retries.
	maxAttempts = 3
	// maxRetryAfter bounds an honoured Retry-After; anything longer aborts the run.
	maxRetryAfter = 60 * time.Second

	listingJSONLimit = int64(32 << 20)
	smallJSONLimit   = int64(1 << 20)

	// pageSize is the files.list page size (the API maximum).
	pageSize = 1000
	// maxPages bounds every paginated listing.
	maxPages = 1000
	// maxTopLevel bounds the picker's first level on large accounts.
	maxTopLevel = 2000

	readonlyScope = "https://www.googleapis.com/auth/drive.readonly"
)

var (
	// driveBaseURL and tokenURL are fixed Google endpoints; tests point them
	// at local fakes. They are never taken from user input or the key file.
	driveBaseURL = "https://www.googleapis.com/drive/v3"
	tokenURL     = "https://oauth2.googleapis.com/token"

	errRetryAfterTooLong = errors.New("google drive asked to retry after more than 60 seconds")
	errInvalidResponse   = errors.New("google drive returned an unexpected response")
	errTooLarge          = errors.New("google drive file exceeds the size limit")
	errEmptyFile         = errors.New("google drive file is empty")
	errSSRFBlocked       = errors.New("google drive redirect was blocked by the SSRF policy")

	// sleep performs every backoff wait; tests replace it to avoid real waits.
	sleep = sleepCtx
)

// client talks to the Drive API as one service account.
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

func (e *httpError) Error() string { return fmt.Sprintf("google drive %s: HTTP %d", e.Op, e.Status) }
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

func (e *transportError) Error() string { return "google drive " + e.Op + ": request failed" }
func (e *transportError) Unwrap() error { return datasource.ErrFetchFailed }

func invalidResponse(op string) error {
	return fmt.Errorf("%w: google drive %s: %w", datasource.ErrFetchFailed, op, errInvalidResponse)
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

// tokenResponse is the body of the OAuth token endpoint.
type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
}

// assertion signs the JWT bearer grant (RFC 7523) for the service account.
func (c *client) assertion(now time.Time) (string, error) {
	claims := jwt.MapClaims{
		"iss":   c.cfg.clientEmail,
		"scope": readonlyScope,
		"aud":   tokenURL,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	}
	if c.cfg.subject != "" {
		claims["sub"] = c.cfg.subject
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if c.cfg.keyID != "" {
		tok.Header["kid"] = c.cfg.keyID
	}
	return tok.SignedString(c.cfg.privateKey)
}

// accessToken returns a cached token, fetching a new one when it is missing,
// about to expire or force is set (after a 401).
func (c *client) accessToken(ctx context.Context, force bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !force && c.token != "" && time.Now().Before(c.tokenExpiry) {
		return c.token, nil
	}
	signed, err := c.assertion(time.Now())
	if err != nil {
		return "", fmt.Errorf("%w: cannot sign the service account assertion", datasource.ErrInvalidConfig)
	}
	form := url.Values{
		"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion":  {signed},
	}
	var tok tokenResponse
	for attempt := 0; ; attempt++ {
		err := c.fetchToken(ctx, form, &tok)
		if err == nil {
			break
		}
		delay, retry, err := classify(err, attempt)
		if !retry || attempt == maxAttempts-1 {
			if status := statusOf(err); status == http.StatusBadRequest || status == http.StatusUnauthorized {
				return "", fmt.Errorf("%w: %w (key revoked, or domain-wide delegation not granted for "+
					"the impersonated user)", datasource.ErrInvalidCredentials, err)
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
	c.token = tok.AccessToken
	c.tokenExpiry = time.Now().Add(max(lifetime-5*time.Minute, time.Minute))
	return c.token, nil
}

func (c *client) fetchToken(ctx context.Context, form url.Values, out *tokenResponse) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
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

// apiGetBytes performs an authenticated GET on a Drive URL with retries on
// throttling, upstream 5xx and transient network errors, and one token
// refresh on 401. Drive also signals rate limits with 403
// userRateLimitExceeded; those bodies are not parsed, so a 403 is final.
func (c *client) apiGetBytes(ctx context.Context, target, op string, limit int64) ([]byte, error) {
	if !strings.HasPrefix(target, driveBaseURL+"/") {
		return nil, invalidResponse(op)
	}
	refreshed := false
	for attempt := 0; ; attempt++ {
		token, err := c.accessToken(ctx, false)
		if err != nil {
			return nil, err
		}
		body, err := c.once(ctx, target, op, token, limit)
		if err == nil {
			return body, nil
		}
		if statusOf(err) == http.StatusUnauthorized && !refreshed {
			refreshed = true
			if _, err := c.accessToken(ctx, true); err != nil {
				return nil, err
			}
			continue
		}
		delay, retry, err := classify(err, attempt)
		if !retry || attempt >= maxAttempts-1 {
			return nil, err
		}
		if err := sleep(ctx, delay); err != nil {
			return nil, err
		}
	}
}

func (c *client) apiGet(ctx context.Context, target, op string, limit int64, out any) error {
	body, err := c.apiGetBytes(ctx, target, op, limit)
	if err != nil {
		return err
	}
	if json.Unmarshal(body, out) != nil {
		return invalidResponse(op)
	}
	return nil
}

func (c *client) once(ctx context.Context, target, op, token string, limit int64) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, invalidResponse(op)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Authorization", "Bearer "+token)
	httpClient := c.api
	if op == "download" || op == "export" {
		httpClient = c.files
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, c.transport(ctx, op, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, &httpError{Op: op, Status: resp.StatusCode, retryAfter: resp.Header.Get("Retry-After")}
	}
	if resp.ContentLength > limit {
		return nil, errTooLarge
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, c.transport(ctx, op, err)
	}
	if int64(len(body)) > limit {
		if op == "download" || op == "export" {
			return nil, errTooLarge
		}
		return nil, invalidResponse(op)
	}
	return body, nil
}

// credentialError maps 401/403 on account-level endpoints to
// ErrInvalidCredentials.
func credentialError(err error) error {
	if status := statusOf(err); status == http.StatusUnauthorized || status == http.StatusForbidden {
		return fmt.Errorf("%w: %w (check that the Google Drive API is enabled in the service "+
			"account's Google Cloud project)", datasource.ErrInvalidCredentials, err)
	}
	return err
}

func driveURL(p string, q url.Values) string {
	return driveBaseURL + p + "?" + q.Encode()
}

// ping obtains a token and reads the account, which proves the key and that
// the Drive API is enabled.
func (c *client) ping(ctx context.Context) error {
	var about struct {
		User struct {
			EmailAddress string `json:"emailAddress"`
		} `json:"user"`
	}
	err := c.apiGet(ctx, driveURL("/about", url.Values{"fields": {"user(emailAddress)"}}), "about",
		smallJSONLimit, &about)
	return credentialError(err)
}

const fileFields = "id,name,mimeType,size,md5Checksum,version,modifiedTime,createdTime,webViewLink,parents,driveId"

// listFiles runs a files.list query across every corpus the account can
// read, following nextPageToken.
func (c *client) listFiles(ctx context.Context, query, op string, capItems int) ([]driveFile, error) {
	q := url.Values{
		"q":                         {query},
		"fields":                    {"nextPageToken,files(" + fileFields + ")"},
		"pageSize":                  {strconv.Itoa(pageSize)},
		"supportsAllDrives":         {"true"},
		"includeItemsFromAllDrives": {"true"},
		"corpora":                   {"allDrives"},
		"orderBy":                   {"name"},
	}
	var out []driveFile
	for range maxPages {
		var page struct {
			Files         []driveFile `json:"files"`
			NextPageToken string      `json:"nextPageToken"`
		}
		if err := c.apiGet(ctx, driveURL("/files", q), op, listingJSONLimit, &page); err != nil {
			return nil, err
		}
		if page.Files == nil {
			page.Files = []driveFile{}
		}
		out = append(out, page.Files...)
		if page.NextPageToken == "" || (capItems > 0 && len(out) >= capItems) {
			return out, nil
		}
		q.Set("pageToken", page.NextPageToken)
	}
	return nil, invalidResponse(op)
}

// quoteQuery escapes a value for a Drive query string literal.
func quoteQuery(v string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v) + "'"
}

func (c *client) listChildren(ctx context.Context, folderID string) ([]driveFile, error) {
	return c.listFiles(ctx, quoteQuery(folderID)+" in parents and trashed = false", "children", 0)
}

func (c *client) listSharedWithMe(ctx context.Context) ([]driveFile, error) {
	return c.listFiles(ctx, "sharedWithMe = true and trashed = false", "shared", maxTopLevel)
}

func (c *client) listSharedDrives(ctx context.Context) ([]sharedDrive, error) {
	q := url.Values{"pageSize": {"100"}, "fields": {"nextPageToken,drives(id,name)"}}
	var out []sharedDrive
	for range maxPages {
		var page struct {
			Drives        []sharedDrive `json:"drives"`
			NextPageToken string        `json:"nextPageToken"`
		}
		if err := c.apiGet(ctx, driveURL("/drives", q), "drives", listingJSONLimit, &page); err != nil {
			return nil, err
		}
		out = append(out, page.Drives...)
		if page.NextPageToken == "" || len(out) >= maxTopLevel {
			return out, nil
		}
		q.Set("pageToken", page.NextPageToken)
	}
	return nil, invalidResponse("drives")
}

func (c *client) getFile(ctx context.Context, id string) (driveFile, error) {
	var f driveFile
	q := url.Values{"fields": {fileFields + ",trashed"}, "supportsAllDrives": {"true"}}
	if err := c.apiGet(ctx, driveURL("/files/"+url.PathEscape(id), q), "file", smallJSONLimit, &f); err != nil {
		return driveFile{}, err
	}
	if f.ID == "" {
		return driveFile{}, invalidResponse("file")
	}
	return f, nil
}

// download fetches a binary file's bytes. Drive serves them under the same
// API host, so the token is required; redirects keep the SSRF policy.
func (c *client) download(ctx context.Context, id string, limit int64) ([]byte, error) {
	q := url.Values{"alt": {"media"}, "supportsAllDrives": {"true"}}
	body, err := c.apiGetBytes(ctx, driveURL("/files/"+url.PathEscape(id), q), "download", limit)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, errEmptyFile
	}
	return body, nil
}

// export converts a Google document to an Office format.
func (c *client) export(ctx context.Context, id, mime string, limit int64) ([]byte, error) {
	q := url.Values{"mimeType": {mime}}
	body, err := c.apiGetBytes(ctx, driveURL("/files/"+url.PathEscape(id)+"/export", q), "export", limit)
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, errEmptyFile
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
