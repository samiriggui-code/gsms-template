package webcrawler

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("SSRF_WHITELIST", "127.0.0.1,localhost")
	utils.ResetSSRFWhitelistForTest()
	sleep = func(context.Context, time.Duration) error { return nil }
	os.Exit(m.Run())
}

// fakeSite serves robots.txt, sitemaps and pages from memory.
type fakeSite struct {
	server *httptest.Server
	mu     sync.Mutex
	files  map[string]fakeFile
	hits   map[string]int
}

type fakeFile struct {
	status      int
	contentType string
	body        []byte
	location    string
}

func newFakeSite(t *testing.T) *fakeSite {
	t.Helper()
	f := &fakeSite{files: map[string]fakeFile{}, hits: map[string]int{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeSite) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	file, ok := f.files[r.URL.RequestURI()]
	f.hits[r.URL.RequestURI()]++
	f.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	if file.location != "" {
		http.Redirect(w, r, file.location, http.StatusFound)
		return
	}
	if file.contentType != "" {
		w.Header().Set("Content-Type", file.contentType)
	}
	status := file.status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	_, _ = w.Write(file.body)
}

func (f *fakeSite) set(path, contentType, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.files[path] = fakeFile{contentType: contentType, body: []byte(body)}
}

func (f *fakeSite) setRaw(path string, file fakeFile) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.files[path] = file
}

func (f *fakeSite) remove(path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.files, path)
}

func (f *fakeSite) hitCount(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hits[path]
}

func (f *fakeSite) url(path string) string { return f.server.URL + path }

func htmlPage(title, text string) string {
	para := strings.Repeat(text+" ", 30)
	return "<!doctype html><html><head><title>" + title + "</title></head><body>" +
		"<nav><a href=\"/\">Accueil</a></nav><article><h1>" + title + "</h1>" +
		"<p>" + para + "</p><p>" + para + "</p><p>" + para + "</p></article>" +
		"<footer>Mentions légales</footer></body></html>"
}

func urlset(entries ...string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>` +
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" ` +
		`xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">` + strings.Join(entries, "") + `</urlset>`
}

func entry(loc, lastmod string) string {
	s := "<url><loc>" + loc + "</loc>"
	if lastmod != "" {
		s += "<lastmod>" + lastmod + "</lastmod>"
	}
	return s + "<image:image><image:loc>" + loc + "/photo.jpg</image:loc></image:image></url>"
}

func gzipped(t *testing.T, s string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(s)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func testConfig(creds map[string]interface{}, ids ...string) *types.DataSourceConfig {
	return &types.DataSourceConfig{Type: types.ConnectorTypeWebCrawler, Credentials: creds, ResourceIDs: ids}
}

type recorder struct {
	items       []types.FetchedItem
	checkpoints int
}

func (h *recorder) Emit(_ context.Context, item types.FetchedItem) error {
	h.items = append(h.items, item)
	return nil
}

func (h *recorder) Checkpoint(context.Context, *types.SyncCursor) error {
	h.checkpoints++
	return nil
}

func (h *recorder) summary() []string {
	var out []string
	for _, it := range h.items {
		switch {
		case it.IsDeleted:
			out = append(out, "delete "+it.Metadata["page_url"])
		case it.Metadata["error_reason_code"] != "":
			out = append(out, "error "+it.Metadata["page_url"]+" "+it.Metadata["error_reason_code"])
		default:
			out = append(out, "page "+it.FileName)
		}
	}
	sort.Strings(out)
	return out
}

func assertList(t *testing.T, got []string, want ...string) {
	t.Helper()
	got = append([]string(nil), got...)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n  %s\nwant:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestParseConfig(t *testing.T) {
	cfg, err := parseConfig(testConfig(map[string]interface{}{
		"site_urls":     "Example.COM\nhttps://example.com/docs#top, example.com",
		"include_paths": "docs\n/blog",
		"exclude_paths": "https://example.com/docs/old",
		"max_pages":     float64(25),
	}))
	if err != nil {
		t.Fatal(err)
	}
	assertList(t, cfg.sites, "https://example.com/", "https://example.com/docs")
	assertList(t, cfg.include, "/docs", "/blog")
	assertList(t, cfg.exclude, "/docs/old")
	if cfg.maxPages != 25 {
		t.Fatalf("maxPages = %d", cfg.maxPages)
	}
	if !cfg.inScope("/docs/a") || cfg.inScope("/docs/old/x") || cfg.inScope("/shop") {
		t.Fatal("path filters not applied")
	}

	for name, creds := range map[string]map[string]interface{}{
		"empty":     {"site_urls": "  "},
		"scheme":    {"site_urls": "ftp://example.com"},
		"userinfo":  {"site_urls": "https://user:pass@example.com"},
		"max pages": {"site_urls": "example.com", "max_pages": "0"},
		"too many":  {"site_urls": manySites(maxSites + 1)},
	} {
		if _, err := parseConfig(testConfig(creds)); !errors.Is(err, datasource.ErrInvalidConfig) {
			t.Errorf("%s: err = %v, want ErrInvalidConfig", name, err)
		}
	}

	if _, err := cfg.selectedSites([]string{"https://evil.example/"}); !errors.Is(err, datasource.ErrInvalidConfig) {
		t.Fatalf("unknown selected site accepted: %v", err)
	}
}

func manySites(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "site%d.example.com\n", i)
	}
	return b.String()
}

func TestRobots(t *testing.T) {
	rb := parseRobots([]byte(`
# comment
User-agent: OtherBot
Disallow: /

User-agent: *
Disallow: /private
Allow: /private/public
Disallow: /*.pdf$
Crawl-delay: 2
Sitemap: https://example.com/sitemap.xml
`))
	cases := map[string]bool{
		"/":                    true,
		"/private":             false,
		"/private/x":           false,
		"/private/public/page": true,
		"/doc.pdf":             false,
		"/doc.pdf?x=1":         true,
	}
	for p, want := range cases {
		if got := rb.allowed(p); got != want {
			t.Errorf("allowed(%q) = %t, want %t", p, got, want)
		}
	}
	if rb.crawlDelay != 2*time.Second || len(rb.sitemaps) != 1 {
		t.Fatalf("crawlDelay=%v sitemaps=%v", rb.crawlDelay, rb.sitemaps)
	}

	specific := parseRobots([]byte("User-agent: *\nDisallow: /\n\n" +
		"User-agent: GsKnora\nUser-agent: other\nDisallow: /admin\n"))
	if !specific.allowed("/page") || specific.allowed("/admin/x") {
		t.Fatal("the gsknora group must replace the * group")
	}
	if !(*robots)(nil).allowed("/x") {
		t.Fatal("no robots.txt must allow everything")
	}
}

func TestParseSitemap(t *testing.T) {
	doc, err := parseSitemap([]byte(urlset(entry("https://e.com/a", "2026-01-02"))), "application/xml")
	if err != nil || len(doc.pages) != 1 || doc.pages[0].url != "https://e.com/a" ||
		doc.pages[0].lastmod != "2026-01-02" {
		t.Fatalf("urlset: %+v %v", doc, err)
	}
	index := `<sitemapindex><sitemap><loc> https://e.com/s1.xml </loc></sitemap></sitemapindex>`
	doc, err = parseSitemap([]byte(index), "")
	if err != nil || len(doc.sitemaps) != 1 || doc.sitemaps[0] != "https://e.com/s1.xml" {
		t.Fatalf("index: %+v %v", doc, err)
	}
	doc, err = parseSitemap([]byte("https://e.com/a\nnot a url\nhttps://e.com/b\n"), "text/plain")
	if err != nil || len(doc.pages) != 2 {
		t.Fatalf("text: %+v %v", doc, err)
	}
	if _, err := parseSitemap([]byte("<html><body>Not found</body></html>"), "text/html"); err == nil {
		t.Fatal("an HTML page must not be taken for a sitemap")
	}
}

func TestKnowledgeFileName(t *testing.T) {
	cases := map[string]string{
		"https://e.com/":                 "e.com/index.md",
		"https://e.com/docs/":            "e.com/docs/index.md",
		"https://e.com/docs/install":     "e.com/docs/install.md",
		"https://e.com/docs/page.html":   "e.com/docs/page.md",
		"https://e.com/caf%C3%A9":        "e.com/café.md",
		"https://e.com/list?page=2":      "e.com/list-" + shortHash("page=2") + ".md",
		"https://e.com/a/b/c/../../d/e/": "e.com/a/d/e/index.md",
		"https://e.com/../../etc/passwd": "e.com/etc/passwd.md",
	}
	for raw, want := range cases {
		u, _ := url.Parse(raw)
		if got := knowledgeFileName(u, ".md"); got != want {
			t.Errorf("%s: got %q, want %q", raw, got, want)
		}
	}
}

// setupSite builds a site with a robots.txt pointing at a sitemap index.
func setupSite(t *testing.T) *fakeSite {
	t.Helper()
	f := newFakeSite(t)
	f.set("/robots.txt", "text/plain",
		"User-agent: *\nDisallow: /private\nSitemap: "+f.url("/sitemap_index.xml")+
			"\nSitemap: https://other.example/sitemap.xml\n")
	f.set("/sitemap_index.xml", "application/xml",
		`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`+
			`<sitemap><loc>`+f.url("/sitemap-pages.xml.gz")+`</loc></sitemap>`+
			`<sitemap><loc>`+f.url("/sitemap-docs.xml")+`</loc></sitemap>`+
			`<sitemap><loc>https://other.example/sitemap.xml</loc></sitemap>`+
			`</sitemapindex>`)
	f.set("/sitemap-pages.xml.gz", "application/gzip", gzipped(t, urlset(
		entry(f.url("/"), "2026-11-01"),
		entry(f.url("/docs/a"), "2026-11-01T10:00:00+01:00"),
		entry(f.url("/docs/b"), ""),
		entry(f.url("/private/secret"), ""),
		entry("https://other.example/page", ""),
		entry(f.url("/logo.png"), ""),
		entry(f.url("/gone"), ""),
	)))
	f.set("/sitemap-docs.xml", "application/xml", urlset(
		entry(f.url("/docs/guide.pdf"), "2026-10-01"),
		entry(f.url("/docs/a"), "2026-11-01T10:00:00+01:00"),
	))
	f.set("/", "text/html; charset=utf-8", htmlPage("Accueil", "Bienvenue sur le site de test GsKnora."))
	f.set("/docs/a", "text/html", htmlPage("Page A", "Contenu de la page A pour la base de connaissances."))
	f.set("/docs/b", "text/html", htmlPage("Page B", "Contenu de la page B, sans date de modification."))
	f.set("/private/secret", "text/html", htmlPage("Secret", "Ne doit jamais être lu."))
	f.set("/docs/guide.pdf", "application/octet-stream", "%PDF-1.4 fake pdf body")
	return f
}

func TestSyncLifecycle(t *testing.T) {
	f := setupSite(t)
	c := NewConnector()
	ds := testConfig(map[string]interface{}{"site_urls": f.server.URL})
	host := datasource.SanitizeFileName(strings.TrimPrefix(f.server.URL, "http://"))

	if err := c.Validate(context.Background(), ds); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	// First run imports every page in scope.
	h := &recorder{}
	cur, err := c.FetchStream(context.Background(), ds, nil, h)
	if err != nil {
		t.Fatal(err)
	}
	assertList(t, h.summary(),
		"page "+host+"/index.md",
		"page "+host+"/docs/a.md",
		"page "+host+"/docs/b.md",
		"page "+host+"/docs/guide.pdf",
	)
	if f.hitCount("/private/secret") != 0 || f.hitCount("/logo.png") != 0 {
		t.Fatal("robots.txt or skipped extension not honoured")
	}
	for _, it := range h.items {
		if it.FileName == host+"/docs/a.md" {
			body := string(it.Content)
			if !strings.Contains(body, "# Page A") || !strings.Contains(body, f.url("/docs/a")) ||
				strings.Contains(body, "Mentions légales") {
				t.Fatalf("unexpected page body:\n%s", body)
			}
			if it.SourceResourceID != f.server.URL+"/" || it.UpdatedAt.IsZero() {
				t.Fatalf("identity: %+v", it)
			}
		}
		if it.FileName == host+"/docs/guide.pdf" && it.ContentType != "application/pdf" {
			t.Fatalf("pdf content type = %q", it.ContentType)
		}
	}

	// Second run: nothing changed. Pages with a lastmod are not even fetched.
	hitsA := f.hitCount("/docs/a")
	h = &recorder{}
	cur, err = c.FetchStream(context.Background(), ds, cur, h)
	if err != nil {
		t.Fatal(err)
	}
	assertList(t, h.summary())
	if f.hitCount("/docs/a") != hitsA {
		t.Fatal("an unchanged lastmod must skip the download")
	}

	// Third run: B changes, A leaves the sitemap.
	f.set("/docs/b", "text/html", htmlPage("Page B", "Nouveau contenu de la page B."))
	f.set("/sitemap-docs.xml", "application/xml", urlset(entry(f.url("/docs/guide.pdf"), "2026-10-01")))
	f.set("/sitemap-pages.xml.gz", "application/gzip", gzipped(t, urlset(
		entry(f.url("/"), "2026-11-01"),
		entry(f.url("/docs/b"), ""),
	)))
	h = &recorder{}
	cur, err = c.FetchStream(context.Background(), ds, cur, h)
	if err != nil {
		t.Fatal(err)
	}
	assertList(t, h.summary(), "page "+host+"/docs/b.md", "delete "+f.url("/docs/a"))

	// A nested sitemap that cannot be read keeps everything: no deletion.
	f.remove("/sitemap-docs.xml")
	h = &recorder{}
	cur, err = c.FetchStream(context.Background(), ds, cur, h)
	if err != nil {
		t.Fatal(err)
	}
	assertList(t, h.summary())

	// The sitemap index itself unreachable: the run fails, nothing deleted.
	f.setRaw("/sitemap_index.xml", fakeFile{status: http.StatusInternalServerError})
	h = &recorder{}
	if _, err := c.FetchStream(context.Background(), ds, cur, h); err == nil {
		t.Fatal("an unreadable sitemap must fail the run")
	}
	assertList(t, h.summary())

	// A forced full run re-imports everything still listed.
	f.set("/sitemap_index.xml", "application/xml",
		`<sitemapindex><sitemap><loc>`+f.url("/sitemap-pages.xml.gz")+`</loc></sitemap></sitemapindex>`)
	h = &recorder{}
	if _, err := c.FetchFullStream(context.Background(), ds, cur, h); err != nil {
		t.Fatal(err)
	}
	assertList(t, h.summary(),
		"page "+host+"/index.md",
		"page "+host+"/docs/b.md",
		"delete "+f.url("/docs/guide.pdf"),
	)
}

func TestSitemapDiscoveryAndScope(t *testing.T) {
	f := newFakeSite(t)
	// No robots.txt, no sitemap_index.xml: /sitemap.xml is found by default.
	f.set("/sitemap.xml", "text/xml", urlset(
		entry(f.url("/docs/install"), ""),
		entry(f.url("/docs/old/legacy"), ""),
		entry(f.url("/blog/news"), ""),
		entry(f.url("/redirect"), ""),
		entry(f.url("/empty"), ""),
	))
	f.set("/docs/install", "text/html", htmlPage("Installation", "Installer GsKnora pas à pas."))
	f.set("/docs/old/legacy", "text/html", htmlPage("Ancien", "Ancienne documentation."))
	f.set("/blog/news", "text/html", htmlPage("Actualité", "Une actualité."))
	host := datasource.SanitizeFileName(strings.TrimPrefix(f.server.URL, "http://"))

	c := NewConnector()
	ds := testConfig(map[string]interface{}{
		"site_urls":     f.server.URL + "/docs/",
		"exclude_paths": "/docs/old",
	})
	h := &recorder{}
	if _, err := c.FetchStream(context.Background(), ds, nil, h); err != nil {
		t.Fatal(err)
	}
	assertList(t, h.summary(), "page "+host+"/docs/install.md")

	// A page redirecting off site becomes an error item; a missing page is
	// simply absent.
	other := newFakeSite(t)
	other.set("/elsewhere", "text/html", htmlPage("Ailleurs", "Un autre site."))
	f.setRaw("/redirect", fakeFile{location: other.url("/elsewhere")})
	ds = testConfig(map[string]interface{}{"site_urls": f.server.URL, "include_paths": "/redirect\n/empty"})
	h = &recorder{}
	if _, err := c.FetchStream(context.Background(), ds, nil, h); err != nil {
		t.Fatal(err)
	}
	assertList(t, h.summary(), "error "+f.url("/redirect")+" "+reasonOffSite)

	// A site without any sitemap is reported.
	empty := newFakeSite(t)
	err := c.Validate(context.Background(), testConfig(map[string]interface{}{"site_urls": empty.server.URL}))
	if err == nil || !strings.Contains(err.Error(), errNoSitemap.Error()) {
		t.Fatalf("missing sitemap: err = %v", err)
	}
}

func TestMaxPagesSkipsDeletions(t *testing.T) {
	f := newFakeSite(t)
	f.set("/sitemap.xml", "application/xml", urlset(entry(f.url("/a"), "2026-01-01"), entry(f.url("/b"), "2026-01-01")))
	f.set("/a", "text/html", htmlPage("A", "Page A."))
	f.set("/b", "text/html", htmlPage("B", "Page B."))
	c := NewConnector()
	all := testConfig(map[string]interface{}{"site_urls": f.server.URL})
	h := &recorder{}
	cur, err := c.FetchStream(context.Background(), all, nil, h)
	if err != nil || len(h.items) != 2 {
		t.Fatalf("items=%d err=%v", len(h.items), err)
	}
	capped := testConfig(map[string]interface{}{"site_urls": f.server.URL, "max_pages": "1"})
	h = &recorder{}
	if _, err := c.FetchStream(context.Background(), capped, cur, h); err != nil {
		t.Fatal(err)
	}
	assertList(t, h.summary())
}

func TestListResources(t *testing.T) {
	c := NewConnector()
	ds := testConfig(map[string]interface{}{"site_urls": "https://example.com\nhttps://example.com/docs/"})
	res, err := c.ListResources(context.Background(), ds, "")
	if err != nil || len(res) != 2 {
		t.Fatalf("res=%v err=%v", res, err)
	}
	if res[1].Name != "example.com/docs" || res[1].ExternalID != "https://example.com/docs/" ||
		res[1].Type != "website" {
		t.Fatalf("resource = %+v", res[1])
	}
	if sub, _ := c.ListResources(context.Background(), ds, res[0].ExternalID); len(sub) != 0 {
		t.Fatal("sites have no children")
	}
}

func TestRetryAfter(t *testing.T) {
	f := newFakeSite(t)
	var calls int
	var mu sync.Mutex
	f.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		calls++
		n := calls
		mu.Unlock()
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte("ok"))
	})
	resp, err := newClient().get(context.Background(), f.url("/x"), 1024)
	if err != nil || string(resp.body) != "ok" || calls != 2 {
		t.Fatalf("resp=%v err=%v calls=%d", resp, err, calls)
	}
	if _, ok := parseRetryAfter("3600", time.Now()); ok {
		t.Fatal("a one-hour Retry-After must not be honoured")
	}
}
