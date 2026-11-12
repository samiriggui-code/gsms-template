package webcrawler

import (
	"context"
	"errors"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

const (
	// checkpointEvery bounds how many cursor mutations may be lost on a crash.
	checkpointEvery = 50
	// politeDelay spaces page requests to one site; a larger robots.txt
	// Crawl-delay wins.
	politeDelay = 300 * time.Millisecond
)

// skippedExtensions are never fetched: media and archives cannot be imported.
var skippedExtensions = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".svg": true, ".ico": true,
	".mp4": true, ".webm": true, ".mov": true, ".mp3": true, ".wav": true, ".ogg": true,
	".zip": true, ".gz": true, ".tar": true, ".rar": true, ".7z": true, ".exe": true, ".dmg": true,
	".css": true, ".js": true, ".json": true, ".xml": true, ".woff": true, ".woff2": true,
}

// syncRun holds the state of one FetchStream / FetchFullStream execution.
type syncRun struct {
	ctx    context.Context
	client *client
	h      datasource.StreamHandler
	cfg    config
	cur    cursor
	limit  int64
	// seen records every page in scope this run; anything known to the
	// cursor but not seen is a deletion candidate.
	seen map[string]bool
	// reconcilable turns false when a site's page list may be incomplete
	// (unreadable nested sitemap, page cap reached): no deletion is then
	// inferred.
	reconcilable bool
	unsaved      int
	lastFetch    time.Time
}

func (c *Connector) runSync(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
	h datasource.StreamHandler, forceFull bool,
) (*types.SyncCursor, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	sites, err := cfg.selectedSites(ds.ResourceIDs)
	if err != nil {
		return nil, err
	}
	cur, changed, err := prepareCursor(old, forceFull)
	if err != nil {
		return nil, err
	}
	r := &syncRun{
		ctx: ctx, client: newClient(), h: h, cfg: cfg, cur: cur, limit: utils.GetMaxFileSize(),
		seen: make(map[string]bool), reconcilable: true,
	}
	if changed {
		r.unsaved++
	}
	sort.Strings(sites)
	for _, site := range sites {
		if err := r.syncSite(site); err != nil {
			return nil, err
		}
	}
	if err := r.reconcile(); err != nil {
		return nil, err
	}
	logger.Infof(ctx, "[WebCrawler] sync finished: %d pages in scope, %d tracked", len(r.seen), len(r.cur.Pages))
	return r.cur.toSyncCursor(), nil
}

func (r *syncRun) canceledOr(err error) error {
	if cause := r.ctx.Err(); cause != nil {
		return errors.Join(datasource.ErrSyncCanceled, cause)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return errors.Join(datasource.ErrSyncCanceled, err)
	}
	return err
}

func (r *syncRun) canceled() error {
	if cause := r.ctx.Err(); cause != nil {
		return errors.Join(datasource.ErrSyncCanceled, cause)
	}
	return nil
}

// abort saves unsaved progress while the context is still valid, then
// returns the source error.
func (r *syncRun) abort(err error) error {
	if canceled := r.canceledOr(err); canceled != err {
		return canceled
	}
	if r.unsaved > 0 {
		if checkpointErr := r.checkpoint(); checkpointErr != nil {
			return errors.Join(err, checkpointErr)
		}
	}
	return err
}

func (r *syncRun) checkpoint() error {
	if err := r.canceled(); err != nil {
		return err
	}
	if err := r.h.Checkpoint(r.ctx, r.cur.toSyncCursor()); err != nil {
		return err
	}
	r.unsaved = 0
	return nil
}

func (r *syncRun) mutated() error {
	r.unsaved++
	if r.unsaved >= checkpointEvery {
		return r.checkpoint()
	}
	return nil
}

func (r *syncRun) emit(item types.FetchedItem) error {
	if err := r.canceled(); err != nil {
		return err
	}
	if err := r.h.Emit(r.ctx, item); err != nil {
		return r.canceledOr(err)
	}
	return nil
}

// syncSite reads the sitemaps of one site, then syncs its pages. A site
// whose robots.txt or sitemap cannot be read stops the run before any
// deletion is emitted.
func (r *syncRun) syncSite(site string) error {
	if err := r.canceled(); err != nil {
		return err
	}
	p, err := plan(r.ctx, r.client, r.cfg, site)
	if err != nil {
		return r.abort(r.canceledOr(err))
	}
	if !p.complete || p.truncated {
		r.reconcilable = false
	}
	logger.Infof(r.ctx, "[WebCrawler] %s: %d pages in scope, %d blocked by robots.txt, complete=%t truncated=%t",
		site, len(p.pages), p.blocked, p.complete, p.truncated)
	delay := max(politeDelay, p.robots.crawlDelay)
	for _, ref := range p.pages {
		if err := r.syncPage(p, ref, delay); err != nil {
			return err
		}
	}
	return nil
}

// wait spaces requests out.
func (r *syncRun) wait(delay time.Duration) error {
	if !r.lastFetch.IsZero() {
		if remaining := delay - time.Since(r.lastFetch); remaining > 0 {
			if err := sleep(r.ctx, remaining); err != nil {
				return r.canceledOr(err)
			}
		}
	}
	r.lastFetch = time.Now()
	return nil
}

// syncPage fetches one page unless its sitemap lastmod is unchanged, and
// emits it only when its content changed. The fingerprint is stored only
// after Emit succeeds.
func (r *syncRun) syncPage(p *sitePlan, ref pageRef, delay time.Duration) error {
	if err := r.canceled(); err != nil {
		return err
	}
	if r.seen[ref.url] {
		return nil
	}
	pageURL, err := url.Parse(ref.url)
	if err != nil || skippedExtensions[strings.ToLower(path.Ext(pageURL.Path))] {
		return nil
	}
	r.seen[ref.url] = true
	prevLastmod, prevHash := splitFingerprint(r.cur.Pages[ref.url])
	if ref.lastmod != "" && prevHash != "" && prevLastmod == ref.lastmod {
		return nil
	}
	if err := r.wait(delay); err != nil {
		return err
	}
	resp, err := r.client.get(r.ctx, ref.url, max(maxHTMLSize, r.limit))
	if err != nil {
		if canceled := r.canceledOr(err); canceled != err {
			return canceled
		}
		if isGone(err) {
			// Listed but gone: treat it like a page removed from the sitemap.
			delete(r.seen, ref.url)
			return nil
		}
		return r.failPage(p, pageURL, ref, fetchReason(err), statusOf(err))
	}
	if final, err := url.Parse(resp.finalURL); err == nil && !sameSite(final.Host, p.host) {
		return r.failPage(p, pageURL, ref, reasonOffSite, 0)
	}
	content, reason := convert(resp, pageURL, r.limit)
	if reason == reasonUnsupported {
		delete(r.seen, ref.url)
		return nil
	}
	if reason != "" {
		return r.failPage(p, pageURL, ref, reason, 0)
	}
	hash := contentHash(content.body)
	fp := fingerprint(ref.lastmod, hash)
	if prevHash == hash {
		// Same text under a new lastmod: remember the lastmod, import nothing.
		r.cur.Pages[ref.url] = fp
		return r.mutated()
	}
	if err := r.emit(r.buildItem(p, pageURL, ref, content)); err != nil {
		return err
	}
	r.cur.Pages[ref.url] = fp
	return r.mutated()
}

// sameSite accepts a redirect between "example.com" and "www.example.com".
func sameSite(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	return strings.TrimPrefix(a, "www.") == strings.TrimPrefix(b, "www.")
}

func fetchReason(err error) string {
	switch {
	case errors.Is(err, errTooLarge):
		return reasonFileTooLarge
	case errors.Is(err, errSSRFBlocked):
		return reasonOffSite
	case statusOf(err) != 0:
		return reasonHTTPError
	default:
		return reasonFetchFailed
	}
}

func (r *syncRun) failPage(p *sitePlan, u *url.URL, ref pageRef, code string, status int) error {
	logger.Warnf(r.ctx, "[WebCrawler] page failed: url=%s code=%s status=%d", ref.url, code, status)
	if err := r.emit(r.errorItem(p, u, ref, code, status)); err != nil {
		return err
	}
	value, known := r.cur.Pages[ref.url]
	_, inBaseline := r.cur.FullSyncBaseline[ref.url]
	if (known && value != "") || (!known && inBaseline) {
		r.cur.Pages[ref.url] = ""
		return r.mutated()
	}
	return nil
}

// reconcile emits deletions for every known page not seen this run, unless a
// page list was incomplete.
func (r *syncRun) reconcile() error {
	if err := r.canceled(); err != nil {
		return err
	}
	if !r.reconcilable {
		logger.Infof(r.ctx, "[WebCrawler] page list incomplete or capped: deletions skipped this run")
		if r.cur.FullSync {
			// Keep tracking baseline pages so a later complete run can remove
			// them; an empty fingerprint forces a fetch if they reappear.
			for id := range r.cur.FullSyncBaseline {
				if _, ok := r.cur.Pages[id]; !ok {
					r.cur.Pages[id] = ""
				}
			}
		}
		return r.finish()
	}
	missing := make(map[string]bool)
	for id := range r.cur.Pages {
		if !r.seen[id] {
			missing[id] = true
		}
	}
	if r.cur.FullSync {
		for id := range r.cur.FullSyncBaseline {
			if !r.seen[id] {
				missing[id] = true
			}
		}
	}
	ids := make([]string, 0, len(missing))
	for id := range missing {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) > 0 && r.unsaved > 0 {
		if err := r.checkpoint(); err != nil {
			return err
		}
	}
	for _, id := range ids {
		if err := r.emit(types.FetchedItem{
			ExternalID: externalID(id),
			IsDeleted:  true,
			Metadata:   map[string]string{"channel": types.ChannelWebCrawler, "page_url": id},
		}); err != nil {
			return err
		}
		delete(r.cur.Pages, id)
		delete(r.cur.FullSyncBaseline, id)
		if err := r.mutated(); err != nil {
			return err
		}
	}
	return r.finish()
}

func (r *syncRun) finish() error {
	if r.cur.FullSync {
		r.cur.FullSync = false
		r.cur.FullSyncBaseline = nil
		r.unsaved++
	}
	if r.unsaved > 0 {
		return r.checkpoint()
	}
	return nil
}

func (r *syncRun) identity(p *sitePlan, u *url.URL, ref pageRef, ext, title string) types.FetchedItem {
	item := types.FetchedItem{
		ExternalID:       externalID(ref.url),
		Title:            title,
		FileName:         knowledgeFileName(u, ext),
		URL:              ref.url,
		SourceResourceID: p.site,
	}
	if t, ok := parseLastmod(ref.lastmod); ok {
		item.UpdatedAt = t
	} else {
		item.UpdatedAt = time.Now().UTC()
	}
	return item
}

func (r *syncRun) buildItem(p *sitePlan, u *url.URL, ref pageRef, content *pageContent) types.FetchedItem {
	item := r.identity(p, u, ref, content.ext, content.title)
	item.Content = content.body
	item.ContentType = content.contentType
	item.Metadata = map[string]string{
		"channel":     types.ChannelWebCrawler,
		"source_type": "web_crawler",
		"page_url":    ref.url,
		"site":        p.site,
		"lastmod":     ref.lastmod,
	}
	return item
}

// errorItem follows the service contract for failed fetches: no content, a
// stable reason code and English fallback text.
func (r *syncRun) errorItem(p *sitePlan, u *url.URL, ref pageRef, code string, status int) types.FetchedItem {
	item := r.identity(p, u, ref, ".md", ref.url)
	item.Metadata = map[string]string{
		"channel":           types.ChannelWebCrawler,
		"source_type":       "web_crawler",
		"page_url":          ref.url,
		"site":              p.site,
		"error":             errorReason(code),
		"error_reason_code": code,
		"error_reason":      errorReason(code),
	}
	if status > 0 {
		item.Metadata["error_reason_code_value"] = strconv.Itoa(status)
	}
	return item
}

// parseLastmod reads the W3C datetime formats sitemaps use.
func parseLastmod(v string) (time.Time, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04Z07:00", "2006-01-02"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}
