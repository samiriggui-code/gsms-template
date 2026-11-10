package webcrawler

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/logger"
)

const (
	// maxSitemapDepth bounds sitemap index nesting.
	maxSitemapDepth = 3
	// maxSitemapFiles bounds how many sitemap documents one site may make us
	// read.
	maxSitemapFiles = 500
)

var errNoSitemap = errors.New("no sitemap found")

// pageRef is one page listed by a sitemap.
type pageRef struct {
	url     string
	lastmod string
}

// sitePlan is what a sync knows about one configured site before fetching
// any page.
type sitePlan struct {
	site   string
	host   string
	robots *robots
	pages  []pageRef
	// complete is false when a nested sitemap could not be read: the page
	// list may then be missing entries, so no deletion may be inferred.
	complete  bool
	truncated bool
	blocked   int
}

// looksLikeSitemap reports an address that points at a sitemap rather than
// at a site.
func looksLikeSitemap(u *url.URL) bool {
	p := strings.ToLower(u.Path)
	return strings.HasSuffix(p, ".xml") || strings.HasSuffix(p, ".xml.gz") ||
		strings.HasSuffix(p, ".txt") || strings.Contains(p, "sitemap")
}

// plan discovers the sitemaps of a site and lists the pages in scope.
func plan(ctx context.Context, c *client, cfg config, site string) (*sitePlan, error) {
	u, err := url.Parse(site)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid website address", datasource.ErrInvalidConfig)
	}
	origin := u.Scheme + "://" + u.Host
	rb, err := fetchRobots(ctx, c, origin)
	if err != nil {
		return nil, err
	}
	p := &sitePlan{site: site, host: u.Host, robots: rb, complete: true}

	var roots []string
	prefix := ""
	guessed := false
	if looksLikeSitemap(u) {
		roots = []string{site}
	} else {
		if u.Path != "/" {
			prefix = u.Path
		}
		for _, sm := range rb.sitemaps {
			if su, err := url.Parse(sm); err == nil && sameHost(su, u.Host) {
				roots = append(roots, su.String())
			}
		}
		if len(roots) == 0 {
			roots = []string{origin + "/sitemap.xml", origin + "/sitemap_index.xml"}
			guessed = true
		}
	}

	seenPage := make(map[string]bool)
	seenMap := make(map[string]bool)
	type queued struct {
		url   string
		depth int
	}
	var queue []queued
	for _, r := range roots {
		queue = append(queue, queued{url: r})
	}
	found := false
	for len(queue) > 0 && !p.truncated {
		next := queue[0]
		queue = queue[1:]
		if seenMap[next.url] {
			continue
		}
		seenMap[next.url] = true
		if len(seenMap) > maxSitemapFiles {
			p.complete = false
			break
		}
		doc, err := fetchSitemap(ctx, c, next.url)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			// A guessed default location that does not exist is not an error.
			if next.depth == 0 && guessed {
				logger.Infof(ctx, "[WebCrawler] no sitemap at %s: %v", next.url, err)
				continue
			}
			if next.depth == 0 {
				return nil, fmt.Errorf("sitemap %s: %w", next.url, err)
			}
			logger.Warnf(ctx, "[WebCrawler] nested sitemap %s unreadable: %v", next.url, err)
			p.complete = false
			continue
		}
		found = true
		for _, child := range doc.sitemaps {
			cu, err := url.Parse(child)
			if err != nil || !sameHost(cu, u.Host) {
				continue
			}
			if next.depth+1 > maxSitemapDepth {
				p.complete = false
				continue
			}
			queue = append(queue, queued{url: cu.String(), depth: next.depth + 1})
		}
		for _, ref := range doc.pages {
			pu, err := url.Parse(ref.url)
			if err != nil || !sameHost(pu, u.Host) {
				continue
			}
			pu.Fragment, pu.RawFragment = "", ""
			if pu.Path == "" {
				pu.Path = "/"
			}
			if prefix != "" && !strings.HasPrefix(pu.Path, prefix) {
				continue
			}
			if !cfg.inScope(pu.Path) {
				continue
			}
			key := pu.String()
			if seenPage[key] {
				continue
			}
			seenPage[key] = true
			if !rb.allowed(pu.RequestURI()) {
				p.blocked++
				continue
			}
			if len(p.pages) >= cfg.maxPages {
				p.truncated = true
				break
			}
			p.pages = append(p.pages, pageRef{url: key, lastmod: strings.TrimSpace(ref.lastmod)})
		}
	}
	if !found {
		return nil, fmt.Errorf("%w: %s: %w", datasource.ErrFetchFailed, site, errNoSitemap)
	}
	return p, nil
}

func sameHost(u *url.URL, host string) bool {
	return (u.Scheme == "http" || u.Scheme == "https") && strings.EqualFold(u.Host, host)
}

// fetchRobots reads robots.txt. A missing file (4xx) allows everything; an
// unreachable one (5xx, network) stops the sync of that site, as RFC 9309
// asks crawlers to assume a full disallow then.
func fetchRobots(ctx context.Context, c *client, origin string) (*robots, error) {
	resp, err := c.get(ctx, origin+"/robots.txt", maxRobotsSize)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if status := statusOf(err); status >= 400 && status < 500 {
			return &robots{}, nil
		}
		if errors.Is(err, errTooLarge) {
			return &robots{}, nil
		}
		return nil, fmt.Errorf("robots.txt of %s: %w", origin, err)
	}
	return parseRobots(resp.body), nil
}

// sitemapDoc is a parsed sitemap or sitemap index.
type sitemapDoc struct {
	pages    []pageRef
	sitemaps []string
}

func fetchSitemap(ctx context.Context, c *client, target string) (*sitemapDoc, error) {
	resp, err := c.get(ctx, target, maxSitemapSize)
	if err != nil {
		return nil, err
	}
	body := resp.body
	if len(body) > 2 && body[0] == 0x1f && body[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, fmt.Errorf("%w: invalid gzip sitemap", datasource.ErrFetchFailed)
		}
		body, err = io.ReadAll(io.LimitReader(zr, maxSitemapSize+1))
		if err != nil || int64(len(body)) > maxSitemapSize {
			return nil, fmt.Errorf("%w: invalid or oversized gzip sitemap", datasource.ErrFetchFailed)
		}
	}
	return parseSitemap(body, resp.contentType)
}

// parseSitemap reads the XML sitemap protocol (urlset and sitemapindex) or
// the plain-text variant (one URL per line). An HTML page is rejected so a
// guessed /sitemap.xml served by a catch-all route is not taken for one.
func parseSitemap(body []byte, contentType string) (*sitemapDoc, error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")))
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("%w: empty sitemap", datasource.ErrFetchFailed)
	}
	if trimmed[0] != '<' {
		if strings.Contains(strings.ToLower(contentType), "html") {
			return nil, fmt.Errorf("%w: not a sitemap", datasource.ErrFetchFailed)
		}
		return parseTextSitemap(trimmed), nil
	}
	doc := &sitemapDoc{}
	dec := xml.NewDecoder(bytes.NewReader(trimmed))
	dec.Strict = false
	var root string
	var inURL, inMap bool
	var field string
	var loc, lastmod strings.Builder
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: unreadable sitemap XML", datasource.ErrFetchFailed)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			if root == "" {
				root = name
				if root != "urlset" && root != "sitemapindex" {
					return nil, fmt.Errorf("%w: not a sitemap", datasource.ErrFetchFailed)
				}
				continue
			}
			switch {
			case name == "url" && root == "urlset":
				inURL = true
				loc.Reset()
				lastmod.Reset()
			case name == "sitemap" && root == "sitemapindex":
				inMap = true
				loc.Reset()
			case (inURL || inMap) && (name == "loc" || name == "lastmod"):
				// Only the sitemap protocol's own elements: extensions such as
				// image:loc live in another namespace.
				if t.Name.Space == "" || strings.Contains(t.Name.Space, "sitemaps.org") {
					field = name
				}
			}
		case xml.CharData:
			switch field {
			case "loc":
				loc.Write(t)
			case "lastmod":
				lastmod.Write(t)
			}
		case xml.EndElement:
			name := strings.ToLower(t.Name.Local)
			switch {
			case name == "loc" || name == "lastmod":
				field = ""
			case name == "url" && inURL:
				inURL = false
				if l := strings.TrimSpace(loc.String()); l != "" {
					doc.pages = append(doc.pages, pageRef{url: l, lastmod: strings.TrimSpace(lastmod.String())})
				}
			case name == "sitemap" && inMap:
				inMap = false
				if l := strings.TrimSpace(loc.String()); l != "" {
					doc.sitemaps = append(doc.sitemaps, l)
				}
			}
		}
	}
	if root == "" {
		return nil, fmt.Errorf("%w: not a sitemap", datasource.ErrFetchFailed)
	}
	return doc, nil
}

func parseTextSitemap(body []byte) *sitemapDoc {
	doc := &sitemapDoc{}
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 64*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "http://") || strings.HasPrefix(line, "https://") {
			doc.pages = append(doc.pages, pageRef{url: line})
		}
	}
	return doc
}

// isGone reports a page the site says no longer exists.
func isGone(err error) bool {
	status := statusOf(err)
	return status == http.StatusNotFound || status == http.StatusGone
}
