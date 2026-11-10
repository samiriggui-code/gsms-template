package webcrawler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/utils"
)

const (
	userAgent      = "Mozilla/5.0 (compatible; GsKnora-WebCrawler/1.0)"
	requestTimeout = 60 * time.Second
	maxAttempts    = 3
	maxRetryAfter  = 30 * time.Second

	// maxSitemapSize caps one sitemap document (the protocol allows 50 MB
	// uncompressed).
	maxSitemapSize = int64(50 << 20)
	// maxRobotsSize caps robots.txt (Google reads the first 500 KiB).
	maxRobotsSize = int64(512 << 10)
	// maxHTMLSize caps an HTML page.
	maxHTMLSize = int64(10 << 20)
)

var (
	errTooLarge    = errors.New("web page exceeds the size limit")
	errSSRFBlocked = errors.New("web redirect was blocked by the SSRF policy")

	// sleep is replaced in tests.
	sleep = sleepCtx
)

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// httpError is a non-2xx answer.
type httpError struct {
	Status     int
	retryAfter string
}

func (e *httpError) Error() string { return fmt.Sprintf("web fetch: HTTP %d", e.Status) }
func (e *httpError) Unwrap() error { return datasource.ErrFetchFailed }

func statusOf(err error) int {
	var h *httpError
	if errors.As(err, &h) {
		return h.Status
	}
	return 0
}

type transportError struct{ transient bool }

func (e *transportError) Error() string { return "web fetch: request failed" }
func (e *transportError) Unwrap() error { return datasource.ErrFetchFailed }

// response is one successful fetch.
type response struct {
	body        []byte
	contentType string
	finalURL    string
}

type client struct {
	http *http.Client
}

func newClient() *client {
	return &client{http: datasource.NewConnectorHTTPClient(requestTimeout)}
}

// get fetches target with retries on 429, 502, 503, 504 and transient
// network errors, honouring a Retry-After up to 30 seconds.
func (c *client) get(ctx context.Context, target string, limit int64) (*response, error) {
	for attempt := 0; ; attempt++ {
		resp, err := c.once(ctx, target, limit)
		if err == nil {
			return resp, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		delay, retry := retryDelay(err, attempt)
		if !retry || attempt >= maxAttempts-1 {
			return nil, err
		}
		if err := sleep(ctx, delay); err != nil {
			return nil, err
		}
	}
}

func retryDelay(err error, attempt int) (time.Duration, bool) {
	base := time.Second << attempt
	var h *httpError
	var t *transportError
	switch {
	case errors.As(err, &h):
		switch h.Status {
		case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable,
			http.StatusGatewayTimeout:
		default:
			return 0, false
		}
		wait, ok := parseRetryAfter(h.retryAfter, time.Now())
		if !ok {
			return 0, false
		}
		return max(base, wait), true
	case errors.As(err, &t):
		return base, t.transient
	default:
		return 0, false
	}
}

// parseRetryAfter returns false when the server asks to wait too long.
func parseRetryAfter(value string, now time.Time) (time.Duration, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, true
	}
	if secs, err := strconv.ParseInt(value, 10, 64); err == nil {
		if secs > int64(maxRetryAfter/time.Second) {
			return 0, false
		}
		return time.Duration(max(secs, 0)) * time.Second, true
	}
	if date, err := http.ParseTime(value); err == nil {
		wait := date.Sub(now)
		if wait > maxRetryAfter {
			return 0, false
		}
		return max(wait, 0), true
	}
	return 0, true
}

func (c *client) once(ctx context.Context, target string, limit int64) (*response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid URL", datasource.ErrFetchFailed)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, utils.ErrSSRFRedirectBlocked) {
			return nil, fmt.Errorf("%w: %w", datasource.ErrFetchFailed, errSSRFBlocked)
		}
		return nil, &transportError{transient: isTransient(err)}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return nil, &httpError{Status: resp.StatusCode, retryAfter: resp.Header.Get("Retry-After")}
	}
	if resp.ContentLength > limit {
		return nil, fmt.Errorf("%w: %w", datasource.ErrFetchFailed, errTooLarge)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &transportError{transient: isTransient(err)}
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%w: %w", datasource.ErrFetchFailed, errTooLarge)
	}
	return &response{
		body:        body,
		contentType: resp.Header.Get("Content-Type"),
		finalURL:    resp.Request.URL.String(),
	}, nil
}

func isTransient(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return true
	}
	return errors.Is(err, io.ErrUnexpectedEOF)
}
