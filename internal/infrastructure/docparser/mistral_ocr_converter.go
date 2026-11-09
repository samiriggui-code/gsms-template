package docparser

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

const (
	mistralOCRBaseURL        = "https://api.mistral.ai/v1"
	mistralOCRDefaultModel   = "mistral-ocr-latest"
	mistralOCRDefaultTimeout = 10 * time.Minute
	mistralOCRMaxResultBytes = 1 << 30
)

// mistralOCRMimeTypes lists the file types sent to the API. Images use the
// image_url document type, everything else document_url.
var mistralOCRMimeTypes = map[string]string{
	"pdf":  "application/pdf",
	"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"png":  "image/png",
}

// MistralOCRReader calls the Mistral OCR API.
type MistralOCRReader struct {
	apiKey  string
	baseURL string
	model   string
	timeout time.Duration
}

// NewMistralOCRReader creates a reader from ParserEngineOverrides.
func NewMistralOCRReader(overrides map[string]string) *MistralOCRReader {
	return &MistralOCRReader{
		apiKey:  strings.TrimSpace(overrides["mistral_ocr_api_key"]),
		baseURL: mistralOCRBaseURL,
		model:   stringOr(overrides["mistral_ocr_model"], mistralOCRDefaultModel),
		timeout: requestTimeoutFromEnv("WEKNORA_MISTRAL_OCR_TIMEOUT", mistralOCRDefaultTimeout),
	}
}

type mistralOCRPage struct {
	Index    int    `json:"index"`
	Markdown string `json:"markdown"`
	Images   []struct {
		ID          string `json:"id"`
		ImageBase64 string `json:"image_base64"`
	} `json:"images"`
}

// Read converts one document to Markdown.
func (c *MistralOCRReader) Read(ctx context.Context, req *types.ReadRequest) (*types.ReadResult, error) {
	if c.apiKey == "" {
		return &types.ReadResult{Error: "Mistral OCR API key is not configured"}, nil
	}
	if len(req.FileContent) == 0 {
		return &types.ReadResult{Error: "no file content provided"}, nil
	}
	fileType := strings.ToLower(strings.TrimPrefix(req.FileType, "."))
	if fileType == "" {
		fileType = strings.ToLower(strings.TrimPrefix(filepath.Ext(req.FileName), "."))
	}
	mimeType, ok := mistralOCRMimeTypes[fileType]
	if !ok {
		return &types.ReadResult{Error: fmt.Sprintf("Mistral OCR does not support .%s files", fileType)}, nil
	}

	logger.Infof(ctx, "[Mistral OCR] Parsing file=%s size=%d model=%s", req.FileName, len(req.FileContent), c.model)

	pages, err := c.process(ctx, req.FileContent, mimeType)
	if err != nil {
		return nil, fmt.Errorf("Mistral OCR: %w", err)
	}

	mdContent, imageRefs := assembleMistralOCRPages(ctx, pages)
	mdContent, imageRefs = ensureOriginalImageRef(req, mdContent, imageRefs)

	logger.Infof(ctx, "[Mistral OCR] Parsed successfully, pages=%d markdown=%d chars, images=%d",
		len(pages), len(mdContent), len(imageRefs))

	return &types.ReadResult{MarkdownContent: mdContent, ImageRefs: imageRefs}, nil
}

func (c *MistralOCRReader) process(ctx context.Context, content []byte, mimeType string) ([]mistralOCRPage, error) {
	dataURI := "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(content)
	document := map[string]string{"type": "document_url", "document_url": dataURI}
	if strings.HasPrefix(mimeType, "image/") {
		document = map[string]string{"type": "image_url", "image_url": dataURI}
	}
	payload, err := json.Marshal(map[string]any{
		"model":                c.model,
		"document":             document,
		"include_image_base64": true,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/ocr", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := utils.NewSSRFSafeHTTPClient(utils.SSRFSafeHTTPClientConfig{Timeout: c.timeout, MaxRedirects: 5})
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, mistralOCRMaxResultBytes))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API status %d: %s", resp.StatusCode, truncateForError(body))
	}

	var result struct {
		Pages []mistralOCRPage `json:"pages"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return result.Pages, nil
}

// assembleMistralOCRPages joins the pages and turns each page's image ids into
// references unique across the document.
func assembleMistralOCRPages(ctx context.Context, pages []mistralOCRPage) (string, []types.ImageRef) {
	var refs []types.ImageRef
	parts := make([]string, 0, len(pages))
	for _, page := range pages {
		md := page.Markdown
		for _, image := range page.Images {
			data, mimeType, err := decodeMistralOCRImage(image.ImageBase64, image.ID)
			if err != nil {
				logger.Warnf(ctx, "[Mistral OCR] Skipping image %s on page %d: %v", image.ID, page.Index, err)
				continue
			}
			filename := fmt.Sprintf("mistral-p%d-%s", page.Index, image.ID)
			ref := "images/" + filename
			md = strings.ReplaceAll(md, "("+image.ID+")", "("+ref+")")
			refs = append(refs, types.ImageRef{
				Filename:    filename,
				OriginalRef: ref,
				MimeType:    mimeType,
				ImageData:   data,
			})
		}
		parts = append(parts, md)
	}
	return strings.Join(parts, "\n\n"), refs
}

// decodeMistralOCRImage accepts a data URI or raw base64.
func decodeMistralOCRImage(encoded, id string) ([]byte, string, error) {
	if encoded == "" {
		return nil, "", fmt.Errorf("no image data")
	}
	mimeType := "image/" + strings.TrimPrefix(strings.ToLower(filepath.Ext(id)), ".")
	if mimeType == "image/" {
		mimeType = "image/png"
	}
	if m := b64DataURIPattern.FindStringSubmatch(encoded); len(m) == 3 {
		mimeType, encoded = "image/"+m[1], m[2]
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, "", fmt.Errorf("decode base64: %w", err)
	}
	return data, mimeType, nil
}

// PingMistralOCR verifies the API key against the models endpoint.
func PingMistralOCR(apiKey string) (bool, string) {
	return pingMistralOCRAt(mistralOCRBaseURL, apiKey)
}

func pingMistralOCRAt(baseURL, apiKey string) (bool, string) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return false, "Aucune clé API Mistral configurée"
	}
	req, err := http.NewRequest(http.MethodGet, baseURL+"/models", nil)
	if err != nil {
		return false, fmt.Sprintf("Échec de construction de la requête : %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := utils.NewSSRFSafeHTTPClient(utils.SSRFSafeHTTPClientConfig{Timeout: 10 * time.Second, MaxRedirects: 5})
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Sprintf("API Mistral injoignable : %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return false, "Clé API Mistral non valide"
	case resp.StatusCode != http.StatusOK:
		return false, fmt.Sprintf("API Mistral en erreur (HTTP %d)", resp.StatusCode)
	}
	return true, ""
}
