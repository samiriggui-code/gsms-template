package webcrawler

import (
	"bufio"
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// robotsAgent is the product token matched against User-agent lines.
const robotsAgent = "gsknora"

// maxCrawlDelay caps a Crawl-delay so one site cannot stall a sync forever.
const maxCrawlDelay = 10 * time.Second

type robotsRule struct {
	allow   bool
	length  int
	pattern *regexp.Regexp
}

// robots holds the rules that apply to this crawler (RFC 9309): the group
// naming "gsknora" when there is one, the "*" group otherwise.
type robots struct {
	rules      []robotsRule
	crawlDelay time.Duration
	sitemaps   []string
}

type robotsGroup struct {
	agents []string
	rules  []robotsRule
	delay  time.Duration
}

// parseRobots never fails: unreadable lines are ignored, as crawlers must.
func parseRobots(body []byte) *robots {
	var groups []*robotsGroup
	var current *robotsGroup
	lastWasAgent := false
	out := &robots{}
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 512*1024)
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		switch key {
		case "user-agent":
			if current == nil || !lastWasAgent {
				current = &robotsGroup{}
				groups = append(groups, current)
			}
			current.agents = append(current.agents, strings.ToLower(value))
			lastWasAgent = true
			continue
		case "allow", "disallow":
			if current != nil && value != "" {
				if re := robotsPattern(value); re != nil {
					rule := robotsRule{allow: key == "allow", length: len(value), pattern: re}
					current.rules = append(current.rules, rule)
				}
			}
		case "crawl-delay":
			if current != nil {
				if secs, err := strconv.ParseFloat(value, 64); err == nil && secs > 0 {
					current.delay = min(time.Duration(secs*float64(time.Second)), maxCrawlDelay)
				}
			}
		case "sitemap":
			if value != "" {
				out.sitemaps = append(out.sitemaps, value)
			}
		}
		lastWasAgent = false
	}
	var specific, wildcard []*robotsGroup
	for _, g := range groups {
		for _, a := range g.agents {
			switch {
			case a == "*":
				wildcard = append(wildcard, g)
			case strings.Contains(a, robotsAgent):
				specific = append(specific, g)
			}
		}
	}
	chosen := wildcard
	if len(specific) > 0 {
		chosen = specific
	}
	for _, g := range chosen {
		out.rules = append(out.rules, g.rules...)
		out.crawlDelay = max(out.crawlDelay, g.delay)
	}
	return out
}

// robotsPattern turns a robots path pattern into an anchored regexp: "*"
// matches any run of characters and a trailing "$" anchors the end.
func robotsPattern(p string) *regexp.Regexp {
	anchored := strings.HasSuffix(p, "$")
	p = strings.TrimSuffix(p, "$")
	parts := strings.Split(p, "*")
	for i, part := range parts {
		parts[i] = regexp.QuoteMeta(part)
	}
	expr := "^" + strings.Join(parts, ".*")
	if anchored {
		expr += "$"
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return nil
	}
	return re
}

// allowed applies the longest matching rule; on a tie Allow wins. A nil
// robots (no robots.txt) allows everything.
func (r *robots) allowed(pathAndQuery string) bool {
	if r == nil {
		return true
	}
	if pathAndQuery == "" {
		pathAndQuery = "/"
	}
	best, allow := -1, true
	for _, rule := range r.rules {
		if !rule.pattern.MatchString(pathAndQuery) {
			continue
		}
		if rule.length > best || (rule.length == best && rule.allow) {
			best, allow = rule.length, rule.allow
		}
	}
	return allow
}
