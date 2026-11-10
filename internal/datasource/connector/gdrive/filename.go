package gdrive

import (
	"path"
	"strings"
	"unicode"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/utils"
)

// knowledgeFileName maps a file to the knowledge base folder convention
// "<root name>/<path below the root>". Every segment is sanitized on its own.
func knowledgeFileName(segments []string) string {
	out := make([]string, len(segments))
	last := len(segments) - 1
	for i, s := range segments {
		if i == last {
			ext := path.Ext(s)
			out[i] = datasource.SanitizeFileName(strings.TrimSuffix(s, ext)) + ext
			continue
		}
		out[i] = datasource.SanitizeFileName(s)
	}
	return strings.Join(out, "/")
}

func externalID(fileID string) string { return "gdrive:" + fileID }

// fingerprint identifies a file version. Binary files carry an MD5; Google
// documents only a version counter and a modification time.
func fingerprint(f driveFile) string {
	return "v:" + f.Version + "|m:" + f.ModifiedTime.UTC().Format("2006-01-02T15:04:05.000Z") +
		"|h:" + f.MD5 + "|s:" + f.Size
}

// cleanName turns a Drive name into a single path segment: Drive allows "/"
// and control characters in names.
func cleanName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || unicode.IsControl(r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
	if name == "" || name == "." || name == ".." {
		return "untitled"
	}
	return name
}

// importName returns the file name the knowledge base receives and whether
// the file is importable: binary files keep their name when the extension is
// supported, Google Docs, Sheets and Slides get the Office extension they
// are exported as, other Google formats and shortcuts are skipped.
func importName(f driveFile) (string, bool) {
	name := cleanName(f.Name)
	if f.isGoogleApp() {
		format, ok := exportFormats[f.MimeType]
		if !ok {
			return "", false
		}
		if !strings.EqualFold(path.Ext(name), format.ext) {
			name += format.ext
		}
		return name, true
	}
	return name, utils.IsSupportedImportExtension(path.Ext(name))
}
