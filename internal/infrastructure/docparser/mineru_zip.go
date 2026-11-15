package docparser

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"mime"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

// extractMarkdownZip reads the shallowest .md file of a MinerU result package
// and the images it references, via markdown or inline HTML <img> syntax.
func extractMarkdownZip(zipData []byte, logLabel string) (string, []types.ImageRef, error) {
	return extractMarkdownZipBounded(zipData, logLabel, maxZipImagesTotalBytes)
}

// extractMarkdownZipBounded is extractMarkdownZip with the accumulated-image
// budget as a parameter, so a test can exercise the limit without materialising
// the production figure.
func extractMarkdownZipBounded(zipData []byte, logLabel string, maxImages int64) (string, []types.ImageRef, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return "", nil, fmt.Errorf("open zip: %w", err)
	}

	// Find .md files
	var mdFiles []string
	entries := make(map[string]*zip.File)
	for _, f := range zr.File {
		entries[f.Name] = f
		if strings.HasSuffix(f.Name, ".md") {
			mdFiles = append(mdFiles, f.Name)
		}
	}
	if len(mdFiles) == 0 {
		return "", nil, fmt.Errorf("no .md file found in zip")
	}
	sort.Slice(mdFiles, func(i, j int) bool {
		di, dj := strings.Count(mdFiles[i], "/"), strings.Count(mdFiles[j], "/")
		if di != dj {
			return di < dj
		}
		return mdFiles[i] < mdFiles[j]
	})

	mdText, err := readZipEntry(entries[mdFiles[0]])
	if err != nil {
		return "", nil, fmt.Errorf("read md file: %w", err)
	}

	mdDir := filepath.Dir(mdFiles[0])

	// Extract referenced images
	var imageRefs []types.ImageRef
	// Every image below is kept in memory until the caller hands the slice on,
	// so the package needs a total budget as well as a per-entry cap: a package
	// of thousands of small entries expands without ever tripping the latter.
	var imageBytes int64
	seen := map[string]bool{}
	for _, imgPath := range extractImageRefsFromContent(mdText) {
		if strings.HasPrefix(imgPath, "http://") || strings.HasPrefix(imgPath, "https://") || strings.HasPrefix(imgPath, "data:") {
			continue
		}
		if seen[imgPath] {
			continue
		}
		seen[imgPath] = true

		resolved := resolveInZip(imgPath, mdDir, entries)
		if resolved == nil {
			logger.Errorf(context.Background(), "[%s] image not found in zip: %s", logLabel, imgPath)
			continue
		}

		imgData, err := readZipEntryBytes(resolved)
		if err != nil {
			logger.Errorf(context.Background(), "[%s] failed to read zip image %s: %v", logLabel, imgPath, err)
			continue
		}
		if imageBytes+int64(len(imgData)) > maxImages {
			return "", nil, fmt.Errorf("%w: images in %q exceed %d bytes",
				errResultPackageTooLarge, logLabel, maxImages)
		}
		imageBytes += int64(len(imgData))

		ext := strings.ToLower(filepath.Ext(resolved.Name))
		if ext == "" {
			ext = ".png"
		}
		mimeType := mime.TypeByExtension(ext)
		if mimeType == "" {
			mimeType = "image/png"
		}

		imageRefs = append(imageRefs, types.ImageRef{
			Filename:    filepath.Base(resolved.Name),
			OriginalRef: imgPath,
			MimeType:    mimeType,
			ImageData:   imgData,
		})
	}

	return mdText, imageRefs, nil
}

func resolveInZip(imgPath, mdDir string, entries map[string]*zip.File) *zip.File {
	candidates := []string{strings.ReplaceAll(imgPath, "\\", "/")}
	if decoded, err := url.PathUnescape(candidates[0]); err == nil && decoded != candidates[0] {
		candidates = append(candidates, decoded)
	}
	for _, c := range candidates {
		c = strings.TrimPrefix(c, "./")
		if f, ok := entries[c]; ok {
			return f
		}
		if mdDir != "" && mdDir != "." {
			if f, ok := entries[mdDir+"/"+c]; ok {
				return f
			}
		}
	}
	return nil
}

// readZipEntry reads a text entry (the package markdown) under the per-entry cap.
func readZipEntry(f *zip.File) (string, error) {
	data, err := readZipEntryCapped(f, maxZipEntryBytes)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// readZipEntryBytes reads a binary entry (an extracted image) under the
// per-entry cap.
func readZipEntryBytes(f *zip.File) ([]byte, error) {
	return readZipEntryCapped(f, maxZipEntryBytes)
}
