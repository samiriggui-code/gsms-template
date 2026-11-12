// Package webcrawler implements the "web_crawler" data source connector: it
// syncs the public pages of one or more websites into a knowledge base by
// reading their sitemaps (sitemap.xml, sitemap indexes, gzip sitemaps).
//
// Each configured site is a selectable resource. A site may be given as its
// home page (the sitemap is then discovered through robots.txt, /sitemap.xml
// or /sitemap_index.xml) or directly as a sitemap URL. Only pages on the same
// host as the configured address are fetched, robots.txt rules are honoured,
// and requests are spaced out so a sync never hammers a site.
//
// HTML pages are reduced to their main content and stored as Markdown; PDF
// and Office documents listed in the sitemap are imported as files. Pages are
// tracked by URL with a fingerprint (sitemap lastmod plus content hash), so an
// unchanged page is not re-imported and a page removed from the sitemap is
// removed from the knowledge base when deletion sync is on.
package webcrawler

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

const (
	// maxSites bounds the number of sites one data source may list.
	maxSites = 20
	// defaultMaxPages is the per-site page cap when none is configured.
	defaultMaxPages = 1000
	// hardMaxPages is the highest per-site cap a user may configure.
	hardMaxPages = 10000
	// maxFilterRules bounds the include and exclude lists.
	maxFilterRules = 50
)

// config is the parsed connector configuration. Nothing in it is secret, but
// it travels in the credentials map like the base URL of other connectors.
type config struct {
	sites    []string
	include  []string
	exclude  []string
	maxPages int
}

func parseConfig(ds *types.DataSourceConfig) (config, error) {
	if ds == nil {
		return config{}, fmt.Errorf("%w: web crawler config is nil", datasource.ErrInvalidConfig)
	}
	raw := credentialString(ds, "site_urls")
	var cfg config
	seen := make(map[string]bool)
	for _, line := range splitList(raw) {
		site, err := normalizeSiteURL(line)
		if err != nil {
			return config{}, err
		}
		if !seen[site] {
			seen[site] = true
			cfg.sites = append(cfg.sites, site)
		}
	}
	if len(cfg.sites) == 0 {
		return config{}, fmt.Errorf("%w: site_urls is required", datasource.ErrInvalidConfig)
	}
	if len(cfg.sites) > maxSites {
		return config{}, fmt.Errorf("%w: at most %d sites per data source", datasource.ErrInvalidConfig, maxSites)
	}
	var err error
	if cfg.include, err = parsePathRules(credentialString(ds, "include_paths")); err != nil {
		return config{}, err
	}
	if cfg.exclude, err = parsePathRules(credentialString(ds, "exclude_paths")); err != nil {
		return config{}, err
	}
	cfg.maxPages = defaultMaxPages
	if v := strings.TrimSpace(credentialString(ds, "max_pages")); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < 1 || n > hardMaxPages {
			return config{}, fmt.Errorf("%w: max_pages must be a number between 1 and %d",
				datasource.ErrInvalidConfig, hardMaxPages)
		}
		cfg.maxPages = n
	}
	return cfg, nil
}

// credentialString reads a string credential; numbers are accepted too since
// JSON clients may send max_pages as a number.
func credentialString(ds *types.DataSourceConfig, key string) string {
	switch v := ds.Credentials[key].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	default:
		return ""
	}
}

// splitList splits on newlines and commas and drops blanks.
func splitList(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool { return r == '\n' || r == '\r' || r == ',' })
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// normalizeSiteURL accepts "example.com", "https://example.com/docs" or a
// sitemap URL, and returns an absolute http(s) URL without fragment or
// credentials. A bare host gets "https://" and a trailing "/".
func normalizeSiteURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("%w: %q is not a valid website address", datasource.ErrInvalidConfig, raw)
	}
	if u.User != nil {
		return "", fmt.Errorf("%w: website addresses must not contain a user name or password",
			datasource.ErrInvalidConfig)
	}
	u.Fragment = ""
	u.RawFragment = ""
	u.Host = strings.ToLower(u.Host)
	if u.Path == "" {
		u.Path = "/"
	}
	// Every request goes through the SSRF-safe client, which checks the
	// resolved address at dial time; no DNS lookup is done here.
	return u.String(), nil
}

// parsePathRules reads one path prefix per line. A missing leading slash is
// added so "blog" and "/blog" mean the same thing.
func parsePathRules(raw string) ([]string, error) {
	rules := splitList(raw)
	if len(rules) > maxFilterRules {
		return nil, fmt.Errorf("%w: at most %d path rules", datasource.ErrInvalidConfig, maxFilterRules)
	}
	for i, r := range rules {
		if strings.Contains(r, "://") {
			if u, err := url.Parse(r); err == nil {
				r = u.Path
			}
		}
		if !strings.HasPrefix(r, "/") {
			r = "/" + r
		}
		rules[i] = r
	}
	return rules, nil
}

// inScope applies the include and exclude path prefixes. An empty include
// list keeps everything; exclusion wins over inclusion.
func (c config) inScope(path string) bool {
	if path == "" {
		path = "/"
	}
	for _, ex := range c.exclude {
		if strings.HasPrefix(path, ex) {
			return false
		}
	}
	if len(c.include) == 0 {
		return true
	}
	for _, in := range c.include {
		if strings.HasPrefix(path, in) {
			return true
		}
	}
	return false
}

// selectedSites returns the sites to sync: the selection when there is one,
// every configured site otherwise. A selected site that is no longer
// configured is rejected so a stale selection never syncs an unknown host.
func (c config) selectedSites(resourceIDs []string) ([]string, error) {
	if len(resourceIDs) == 0 {
		return append([]string(nil), c.sites...), nil
	}
	known := make(map[string]bool, len(c.sites))
	for _, s := range c.sites {
		known[s] = true
	}
	out := make([]string, 0, len(resourceIDs))
	for _, id := range resourceIDs {
		if !known[id] {
			return nil, fmt.Errorf("%w: %s is not one of the configured websites", datasource.ErrInvalidConfig, id)
		}
		out = append(out, id)
	}
	return out, nil
}

// Error reason codes surfaced on error items; the frontend localises them via
// datasource.syncError.<code>.
const (
	reasonFileTooLarge = "web_file_too_large"
	reasonEmptyPage    = "web_empty_page"
	reasonUnsupported  = "web_unsupported_type"
	reasonOffSite      = "web_redirected_off_site"
	reasonHTTPError    = "web_http_error"
	reasonFetchFailed  = "web_fetch_failed"
)

var reasonText = map[string]string{
	reasonFileTooLarge: "The page exceeds the configured size limit",
	reasonEmptyPage:    "The page has no readable content",
	reasonUnsupported:  "The page type cannot be imported",
	reasonOffSite:      "The page redirects to another website",
	reasonHTTPError:    "The website answered with an error",
	reasonFetchFailed:  "Failed to fetch the page",
}

func errorReason(code string) string {
	if text, ok := reasonText[code]; ok {
		return text
	}
	return reasonText[reasonFetchFailed]
}
