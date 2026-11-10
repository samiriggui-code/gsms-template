package docparser

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

const (
	doclingPollInterval = 3 * time.Second
	// doclingDefaultTimeout bounds one conversion. The service usually runs on
	// CPU, where a long PDF takes minutes; WEKNORA_DOCLING_TIMEOUT overrides it.
	doclingDefaultTimeout = 30 * time.Minute
	doclingRequestTimeout = 5 * time.Minute
	doclingMaxResultBytes = 1 << 30
)

// doclingInlineImagePattern matches the data-URI images Docling embeds in its
// Markdown when image_export_mode is "embedded".
var doclingInlineImagePattern = regexp.MustCompile(
	`!\[([^\]]*)\]\(data:image/([a-zA-Z0-9.+-]+);base64,([A-Za-z0-9+/=\s]+)\)`,
)

// DoclingReader calls a self-hosted docling-serve instance.
// Flow: POST /v1/convert/file/async → poll /v1/status/poll/{id} → GET /v1/result/{id}.
// The asynchronous routes are used because the synchronous one gives up after
// the server's sync-wait limit, which long PDFs exceed on CPU.
type DoclingReader struct {
	endpoint     string
	apiKey       string
	ocrMode      string
	timeout      time.Duration
	pollInterval time.Duration
}

// NewDoclingReader creates a reader from ParserEngineOverrides.
func NewDoclingReader(overrides map[string]string) *DoclingReader {
	return &DoclingReader{
		endpoint:     strings.TrimRight(strings.TrimSpace(overrides["docling_endpoint"]), "/"),
		apiKey:       strings.TrimSpace(overrides["docling_api_key"]),
		ocrMode:      strings.TrimSpace(overrides["docling_ocr_mode"]),
		timeout:      requestTimeoutFromEnv("WEKNORA_DOCLING_TIMEOUT", doclingDefaultTimeout),
		pollInterval: doclingPollInterval,
	}
}

// Read converts one document to Markdown.
func (c *DoclingReader) Read(ctx context.Context, req *types.ReadRequest) (*types.ReadResult, error) {
	if c.endpoint == "" {
		return &types.ReadResult{Error: "Docling endpoint is not configured"}, nil
	}
	if err := utils.ValidateURLForSSRF(c.endpoint); err != nil {
		return &types.ReadResult{Error: fmt.Sprintf("Docling URL blocked by SSRF check: %v", err)}, nil
	}
	if len(req.FileContent) == 0 {
		return &types.ReadResult{Error: "no file content provided"}, nil
	}

	logger.Infof(ctx, "[Docling] Parsing file=%s size=%d via %s", req.FileName, len(req.FileContent), c.endpoint)

	taskID, err := c.submit(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("docling submit: %w", err)
	}
	if err := c.waitForTask(ctx, taskID); err != nil {
		return nil, fmt.Errorf("docling poll: %w", err)
	}
	mdContent, err := c.fetchMarkdown(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("docling result: %w", err)
	}

	mdContent, imageRefs := extractDoclingImages(ctx, mdContent)
	mdContent, imageRefs = ensureOriginalImageRef(req, mdContent, imageRefs)

	logger.Infof(ctx, "[Docling] Parsed successfully, markdown=%d chars, images=%d", len(mdContent), len(imageRefs))

	return &types.ReadResult{MarkdownContent: mdContent, ImageRefs: imageRefs}, nil
}

// doclingFormFields lists the conversion options. force_ocr stays off in every
// mode, so a PDF that already holds text keeps it and only images are read.
func doclingFormFields(ocrMode string) map[string]string {
	fields := map[string]string{
		"to_formats":        "md",
		"image_export_mode": "embedded",
		"do_ocr":            "true",
		"table_mode":        "accurate",
	}
	if ocrMode != types.DoclingOCRModeFast {
		// The service's default engine has no French model and drops accents.
		fields["ocr_preset"] = "easyocr"
		fields["ocr_lang"] = "fr"
	}
	return fields
}

func (c *DoclingReader) submit(ctx context.Context, req *types.ReadRequest) (string, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for field, value := range doclingFormFields(c.ocrMode) {
		if err := writer.WriteField(field, value); err != nil {
			return "", fmt.Errorf("write field %s: %w", field, err)
		}
	}
	part, err := writer.CreateFormFile("files", filepath.Base(minerUUploadFileName(req.FileName, req.FileType)))
	if err != nil {
		return "", fmt.Errorf("create form file: %w", err)
	}
	if _, err := part.Write(req.FileContent); err != nil {
		return "", fmt.Errorf("write file content: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("close form: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/v1/convert/file/async", &body)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	var task doclingTask
	if err := c.doJSON(httpReq, &task); err != nil {
		return "", err
	}
	if task.TaskID == "" {
		return "", fmt.Errorf("service returned no task_id")
	}
	return task.TaskID, nil
}

type doclingTask struct {
	TaskID     string `json:"task_id"`
	TaskStatus string `json:"task_status"`
}

func (c *DoclingReader) waitForTask(ctx context.Context, taskID string) error {
	deadline := time.Now().Add(c.timeout)
	for {
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"/v1/status/poll/"+taskID, nil)
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}
		var task doclingTask
		if err := c.doJSON(httpReq, &task); err != nil {
			return err
		}
		switch task.TaskStatus {
		case "success":
			return nil
		case "failure":
			return fmt.Errorf("conversion task %s failed", taskID)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("conversion task %s still %q after %s", taskID, task.TaskStatus, c.timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(c.pollInterval):
		}
	}
}

type doclingResult struct {
	Document struct {
		MarkdownContent string `json:"md_content"`
	} `json:"document"`
	Status string            `json:"status"`
	Errors []json.RawMessage `json:"errors"`
}

func (c *DoclingReader) fetchMarkdown(ctx context.Context, taskID string) (string, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"/v1/result/"+taskID, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	var result doclingResult
	if err := c.doJSON(httpReq, &result); err != nil {
		return "", err
	}
	if result.Status != "success" && result.Status != "partial_success" {
		return "", fmt.Errorf("conversion status %q, %d error(s)", result.Status, len(result.Errors))
	}
	if result.Status == "partial_success" {
		logger.Warnf(ctx, "[Docling] Partial conversion for task %s: %d error(s)", taskID, len(result.Errors))
	}
	return result.Document.MarkdownContent, nil
}

func (c *DoclingReader) doJSON(httpReq *http.Request, out any) error {
	if c.apiKey != "" {
		httpReq.Header.Set("X-Api-Key", c.apiKey)
	}
	client := utils.NewSSRFSafeHTTPClient(utils.SSRFSafeHTTPClientConfig{
		Timeout:      doclingRequestTimeout,
		MaxRedirects: 5,
	})
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("HTTP request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, doclingMaxResultBytes))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d: %s", resp.StatusCode, truncateForError(body))
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

// extractDoclingImages moves embedded data-URI images out of the Markdown so
// the document pipeline stores them like any other engine's images.
func extractDoclingImages(ctx context.Context, md string) (string, []types.ImageRef) {
	var refs []types.ImageRef
	replaced := doclingInlineImagePattern.ReplaceAllStringFunc(md, func(match string) string {
		parts := doclingInlineImagePattern.FindStringSubmatch(match)
		data, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(parts[3]), ""))
		if err != nil {
			logger.Warnf(ctx, "[Docling] Skipping undecodable embedded image: %v", err)
			return ""
		}
		filename := fmt.Sprintf("docling-%d.%s", len(refs)+1, parts[2])
		ref := "images/" + filename
		refs = append(refs, types.ImageRef{
			Filename:    filename,
			OriginalRef: ref,
			MimeType:    "image/" + parts[2],
			ImageData:   data,
		})
		return fmt.Sprintf("![%s](%s)", parts[1], ref)
	})
	return replaced, refs
}

// truncateForError keeps service error bodies short enough to log and display.
func truncateForError(body []byte) string {
	const maxLen = 500
	if len(body) > maxLen {
		return string(body[:maxLen]) + "…"
	}
	return string(body)
}

// PingDocling checks that a docling-serve instance answers on its health route.
func PingDocling(endpoint string) (bool, string) {
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if endpoint == "" {
		return false, "Aucun endpoint Docling configuré"
	}
	if err := utils.ValidateURLForSSRF(endpoint); err != nil {
		return false, fmt.Sprintf("URL Docling bloquée par le contrôle SSRF : %v", err)
	}
	client := utils.NewSSRFSafeHTTPClient(utils.SSRFSafeHTTPClientConfig{Timeout: 5 * time.Second, MaxRedirects: 5})
	resp, err := client.Get(endpoint + "/health")
	if err != nil {
		return false, fmt.Sprintf("Service Docling injoignable : %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Sprintf("Service Docling en erreur (HTTP %d)", resp.StatusCode)
	}
	return true, ""
}
