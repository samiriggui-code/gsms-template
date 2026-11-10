package sharepoint

import (
	"net/url"
	"path"
	"strings"
	"unicode"

	"github.com/Tencent/WeKnora/internal/datasource"
)

// knowledgeFileName maps a library file to the knowledge base folder
// convention "<library label>/<path inside the library>". Every segment is
// sanitized on its own; depth and length limits are applied by the service.
func knowledgeFileName(label, filePath string) string {
	segments := strings.Split(strings.TrimPrefix(filePath, "/"), "/")
	last := len(segments) - 1
	for i := 0; i < last; i++ {
		segments[i] = datasource.SanitizeFileName(segments[i])
	}
	ext := path.Ext(segments[last])
	segments[last] = datasource.SanitizeFileName(strings.TrimSuffix(segments[last], ext)) + ext
	return datasource.SanitizeFileName(label) + "/" + strings.Join(segments, "/")
}

func externalID(driveID, filePath string) string {
	return "sharepoint:" + driveID + ":" + filePath
}

// fingerprint identifies a file version: the item id, its content tag (cTag
// changes only when the bytes change, falling back to the eTag) and its size.
func fingerprint(item driveItem) string {
	tag := item.CTag
	if tag == "" {
		tag = item.ETag
	}
	var size int64
	if item.Size != nil {
		size = *item.Size
	}
	return "i:" + item.ID + "|t:" + tag + "|s:" + formatInt(size)
}

func formatInt(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// validEntryName accepts a single non-empty path segment.
func validEntryName(name string) bool {
	return name != "" && name != "." && name != ".." &&
		!strings.ContainsAny(name, "/\\") && !strings.ContainsFunc(name, unicode.IsControl)
}

// libraryLabel names a library "<site> - <library>" from the drive's web URL
// (".../sites/<site>/..." or ".../teams/<site>/..."), so the many libraries
// called "Documents" stay apart in the knowledge base.
func libraryLabel(d drive) string {
	name := strings.TrimSpace(d.Name)
	if name == "" {
		name = "SharePoint"
	}
	u, err := url.Parse(d.WebURL)
	if err != nil {
		return name
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] == "sites" || parts[i] == "teams" {
			if siteName, err := url.PathUnescape(parts[i+1]); err == nil && siteName != "" {
				return siteName + " - " + name
			}
		}
	}
	return name
}
