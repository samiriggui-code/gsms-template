package whatsapp

import (
	"regexp"
	"strings"
	"unicode/utf16"
)

// MaxTextLength is the WhatsApp limit for a text message body.
const MaxTextLength = 4096

var (
	headingPattern = regexp.MustCompile(`(?m)^#{1,6}[ \t]+(.+?)[ \t]*#*[ \t]*$`)
	boldPattern    = regexp.MustCompile(`\*\*([^*\n]+?)\*\*|__([^_\n]+?)__`)
	imagePattern   = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	linkPattern    = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	strikePattern  = regexp.MustCompile(`~~([^~\n]+?)~~`)
)

// ToWhatsAppText adapts the agent's Markdown to WhatsApp formatting, which
// only knows *bold*, _italic_, ~strike~ and ```mono```: headings and **bold**
// become *bold*, links become "text (url)". Everything else is left as is.
func ToWhatsAppText(md string) string {
	s := strings.ReplaceAll(md, "\r\n", "\n")
	s = imagePattern.ReplaceAllStringFunc(s, func(m string) string {
		parts := imagePattern.FindStringSubmatch(m)
		if strings.TrimSpace(parts[1]) == "" {
			return parts[2]
		}
		return parts[1] + " : " + parts[2]
	})
	s = linkPattern.ReplaceAllStringFunc(s, func(m string) string {
		parts := linkPattern.FindStringSubmatch(m)
		if parts[1] == parts[2] {
			return parts[2]
		}
		return parts[1] + " (" + parts[2] + ")"
	})
	s = boldPattern.ReplaceAllStringFunc(s, func(m string) string {
		parts := boldPattern.FindStringSubmatch(m)
		inner := parts[1]
		if inner == "" {
			inner = parts[2]
		}
		return "*" + strings.TrimSpace(inner) + "*"
	})
	s = headingPattern.ReplaceAllStringFunc(s, func(m string) string {
		inner := strings.TrimSpace(headingPattern.FindStringSubmatch(m)[1])
		inner = strings.Trim(inner, "*")
		return "*" + inner + "*"
	})
	s = strikePattern.ReplaceAllString(s, "~$1~")
	return strings.TrimSpace(s)
}

// textLength counts UTF-16 code units: an emoji outside the BMP counts twice,
// which keeps every chunk under the platform limit whatever the counting rule.
func textLength(s string) int {
	n := 0
	for _, r := range s {
		if l := utf16.RuneLen(r); l > 0 {
			n += l
		} else {
			n += 2
		}
	}
	return n
}

// SplitMessage cuts text into chunks of at most limit characters, preferring
// paragraph breaks, then line breaks, then spaces. Empty text gives no chunk.
func SplitMessage(text string, limit int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if limit <= 0 {
		limit = MaxTextLength
	}
	var chunks []string
	for textLength(text) > limit {
		cut := prefixWithin(text, limit)
		best := -1
		for _, sep := range []string{"\n\n", "\n", " "} {
			if i := strings.LastIndex(cut, sep); i > len(cut)/2 {
				best = i
				break
			}
		}
		if best <= 0 {
			best = len(cut)
		}
		chunk := strings.TrimSpace(text[:best])
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
		text = strings.TrimSpace(text[best:])
	}
	if text != "" {
		chunks = append(chunks, text)
	}
	return chunks
}

// prefixWithin returns the longest prefix of s (on a rune boundary) whose
// length is at most limit.
func prefixWithin(s string, limit int) string {
	n := 0
	for i, r := range s {
		l := utf16.RuneLen(r)
		if l < 0 {
			l = 2
		}
		if n+l > limit {
			return s[:i]
		}
		n += l
	}
	return s
}
