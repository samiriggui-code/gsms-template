package webcrawler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"

	readability "codeberg.org/readeck/go-readability/v2"
	htmltomd "github.com/JohannesKaufmann/html-to-markdown/v2"

	"github.com/Tencent/WeKnora/internal/datasource"
)

// fileTypes maps the document extensions imported as files to their MIME
// type. Anything else that is not HTML is skipped.
var fileTypes = map[string]string{
	".pdf":  "application/pdf",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".doc":  "application/msword",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".xls":  "application/vnd.ms-excel",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".ppt":  "application/vnd.ms-powerpoint",
	".txt":  "text/plain",
	".md":   "text/markdown",
	".csv":  "text/csv",
}

func extForMIME(mediaType string) string {
	for ext, m := range fileTypes {
		if m == mediaType {
			return ext
		}
	}
	return ""
}

// pageContent is what one fetched page becomes in the knowledge base.
type pageContent struct {
	title       string
	body        []byte
	contentType string
	ext         string
}

// convert turns a fetched page into Markdown (HTML) or a file (documents).
// The second result is a reason code when the page cannot be imported.
func convert(resp *response, pageURL *url.URL, fileLimit int64) (*pageContent, string) {
	mediaType, _, _ := mime.ParseMediaType(resp.contentType)
	if mediaType == "" {
		mediaType, _, _ = mime.ParseMediaType(http.DetectContentType(resp.body))
	}
	mediaType = strings.ToLower(mediaType)
	urlExt := strings.ToLower(path.Ext(pageURL.Path))

	if mediaType == "text/html" || mediaType == "application/xhtml+xml" {
		return convertHTML(resp.body, pageURL)
	}
	ext := extForMIME(mediaType)
	if ext == "" {
		// Servers often send documents as application/octet-stream.
		if _, ok := fileTypes[urlExt]; ok && (mediaType == "application/octet-stream" || mediaType == "") {
			ext = urlExt
		}
	}
	if ext == "" {
		return nil, reasonUnsupported
	}
	if int64(len(resp.body)) > fileLimit {
		return nil, reasonFileTooLarge
	}
	if len(bytes.TrimSpace(resp.body)) == 0 {
		return nil, reasonEmptyPage
	}
	return &pageContent{
		title:       strings.TrimSuffix(lastSegment(pageURL), path.Ext(lastSegment(pageURL))),
		body:        resp.body,
		contentType: fileTypes[ext],
		ext:         ext,
	}, ""
}

func convertHTML(body []byte, pageURL *url.URL) (*pageContent, string) {
	article, err := readability.FromReader(bytes.NewReader(body), pageURL)
	if err != nil || article.Node == nil {
		return nil, reasonEmptyPage
	}
	var buf bytes.Buffer
	if err := article.RenderHTML(&buf); err != nil {
		return nil, reasonEmptyPage
	}
	md, err := htmltomd.ConvertString(buf.String())
	if err != nil {
		return nil, reasonEmptyPage
	}
	md = strings.TrimSpace(md)
	if md == "" {
		return nil, reasonEmptyPage
	}
	title := strings.TrimSpace(article.Title())
	if title == "" {
		title = lastSegment(pageURL)
	}
	// The address is part of the text so answers can cite the page.
	content := "# " + title + "\n\n" + "Source : " + pageURL.String() + "\n\n" + md + "\n"
	return &pageContent{title: title, body: []byte(content), contentType: "text/markdown", ext: ".md"}, ""
}

func lastSegment(u *url.URL) string {
	p := strings.TrimSuffix(u.Path, "/")
	if p == "" {
		return u.Host
	}
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		p = p[i+1:]
	}
	if s, err := url.PathUnescape(p); err == nil {
		p = s
	}
	return p
}

// knowledgeFileName maps a page to "<host>/<path>.<ext>": a path ending in
// "/" becomes ".../index.md", and a query string adds a short hash so two
// pages never share a name.
func knowledgeFileName(u *url.URL, ext string) string {
	segments := []string{u.Host}
	dir := strings.HasSuffix(u.Path, "/") || u.Path == ""
	// Clean removes "." and ".." so a crafted URL cannot climb out of the
	// host folder.
	p := path.Clean("/" + u.Path)
	for _, s := range strings.Split(strings.Trim(p, "/"), "/") {
		if s == "" {
			continue
		}
		if dec, err := url.PathUnescape(s); err == nil {
			s = dec
		}
		segments = append(segments, s)
	}
	if dir || len(segments) == 1 {
		segments = append(segments, "index")
	}
	last := segments[len(segments)-1]
	last = strings.TrimSuffix(last, path.Ext(last))
	if last == "" {
		last = "index"
	}
	if u.RawQuery != "" {
		last += "-" + shortHash(u.RawQuery)
	}
	segments[len(segments)-1] = last
	for i, s := range segments {
		segments[i] = datasource.SanitizeFileName(s)
	}
	return strings.Join(segments, "/") + ext
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:4])
}

// externalID is stable per URL and short enough for any column.
func externalID(pageURL string) string {
	sum := sha256.Sum256([]byte(pageURL))
	return "web:" + hex.EncodeToString(sum[:16])
}

// contentHash identifies the imported content of a page.
func contentHash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:16])
}

// fingerprint joins the sitemap lastmod and the content hash. The lastmod
// part lets an unchanged page be skipped without downloading it; the hash
// part avoids re-importing a page whose lastmod moved but whose text did not.
func fingerprint(lastmod, hash string) string { return "l:" + lastmod + "|h:" + hash }

func splitFingerprint(fp string) (lastmod, hash string) {
	l, h, ok := strings.Cut(fp, "|h:")
	if !ok || !strings.HasPrefix(l, "l:") {
		return "", ""
	}
	return strings.TrimPrefix(l, "l:"), h
}
