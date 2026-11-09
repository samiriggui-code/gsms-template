package docparser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const tinyPNGBase64 = "iVBORw0KGgo="

func newFakeDocling(t *testing.T, taskStatus, resultBody string) *httptest.Server {
	t.Helper()
	polls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/convert/file/async", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "secret", r.Header.Get("X-Api-Key"))
		require.NoError(t, r.ParseMultipartForm(1<<20))
		assert.Equal(t, "md", r.FormValue("to_formats"))
		assert.Equal(t, "embedded", r.FormValue("image_export_mode"))
		assert.Equal(t, "accurate", r.FormValue("table_mode"))
		assert.Equal(t, "easyocr", r.FormValue("ocr_preset"), "le français est le mode par défaut")
		assert.Equal(t, "fr", r.FormValue("ocr_lang"))
		assert.Empty(t, r.FormValue("force_ocr"), "le texte déjà présent dans un PDF doit être conservé")
		require.Len(t, r.MultipartForm.File["files"], 1)
		assert.Equal(t, "rapport.pdf", r.MultipartForm.File["files"][0].Filename)
		_, _ = w.Write([]byte(`{"task_id":"t1","task_status":"pending"}`))
	})
	mux.HandleFunc("/v1/status/poll/t1", func(w http.ResponseWriter, _ *http.Request) {
		polls++
		status := taskStatus
		if polls == 1 {
			status = "started"
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"task_id": "t1", "task_status": status})
	})
	mux.HandleFunc("/v1/result/t1", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(resultBody))
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newTestDoclingReader(endpoint string) *DoclingReader {
	reader := NewDoclingReader(map[string]string{"docling_endpoint": endpoint + "/", "docling_api_key": "secret"})
	reader.pollInterval = time.Millisecond
	return reader
}

func TestDoclingReaderConvertsAndExtractsImages(t *testing.T) {
	allowLoopbackSSRF(t)
	result, err := json.Marshal(map[string]any{
		"status": "success",
		"document": map[string]string{
			"md_content": "# Titre\n\n![Figure](data:image/png;base64," + tinyPNGBase64 + ")\n",
		},
	})
	require.NoError(t, err)
	server := newFakeDocling(t, "success", string(result))

	got, err := newTestDoclingReader(server.URL).Read(context.Background(), &types.ReadRequest{
		FileContent: []byte("%PDF"), FileName: "rapport.pdf", FileType: "pdf",
	})

	require.NoError(t, err)
	assert.Empty(t, got.Error)
	assert.Equal(t, "# Titre\n\n![Figure](images/docling-1.png)\n", got.MarkdownContent)
	require.Len(t, got.ImageRefs, 1)
	assert.Equal(t, "images/docling-1.png", got.ImageRefs[0].OriginalRef)
	assert.Equal(t, "image/png", got.ImageRefs[0].MimeType)
	assert.NotEmpty(t, got.ImageRefs[0].ImageData)
}

func TestDoclingFormFieldsFollowOCRMode(t *testing.T) {
	for _, mode := range []string{"", types.DoclingOCRModeFrench} {
		fields := doclingFormFields(mode)
		assert.Equal(t, "easyocr", fields["ocr_preset"], "mode %q", mode)
		assert.Equal(t, "fr", fields["ocr_lang"], "mode %q", mode)
	}

	fast := doclingFormFields(types.DoclingOCRModeFast)
	assert.NotContains(t, fast, "ocr_preset")
	assert.NotContains(t, fast, "ocr_lang")
	assert.Equal(t, "true", fast["do_ocr"])
}

func TestDoclingReaderReadsOCRModeFromOverrides(t *testing.T) {
	reader := NewDoclingReader((&types.ParserEngineConfig{DoclingOCRMode: types.DoclingOCRModeFast}).ToOverridesMap())

	assert.Equal(t, types.DoclingOCRModeFast, reader.ocrMode)
}

func TestDoclingReaderReportsFailedTask(t *testing.T) {
	allowLoopbackSSRF(t)
	server := newFakeDocling(t, "failure", `{}`)

	_, err := newTestDoclingReader(server.URL).Read(context.Background(), &types.ReadRequest{
		FileContent: []byte("%PDF"), FileName: "rapport.pdf", FileType: "pdf",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed")
}

func TestDoclingReaderRejectsFailedConversionResult(t *testing.T) {
	allowLoopbackSSRF(t)
	server := newFakeDocling(t, "success", `{"status":"failure","errors":[{"error_message":"boom"}]}`)

	_, err := newTestDoclingReader(server.URL).Read(context.Background(), &types.ReadRequest{
		FileContent: []byte("%PDF"), FileName: "rapport.pdf", FileType: "pdf",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "1 error")
}

func TestDoclingReaderRequiresEndpoint(t *testing.T) {
	got, err := NewDoclingReader(nil).Read(context.Background(), &types.ReadRequest{FileContent: []byte("x")})

	require.NoError(t, err)
	assert.Contains(t, got.Error, "not configured")
}

func TestPingDocling(t *testing.T) {
	allowLoopbackSSRF(t)
	server := newFakeDocling(t, "success", `{}`)

	ok, reason := PingDocling(server.URL)
	assert.True(t, ok, reason)

	ok, reason = PingDocling("")
	assert.False(t, ok)
	assert.NotEmpty(t, reason)
}

func newFakeMistral(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func newTestMistralReader(baseURL string) *MistralOCRReader {
	reader := NewMistralOCRReader(map[string]string{"mistral_ocr_api_key": " key "})
	reader.baseURL = baseURL
	return reader
}

func TestMistralOCRReaderMakesImageRefsUniqueAcrossPages(t *testing.T) {
	allowLoopbackSSRF(t)
	server := newFakeMistral(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/ocr", r.URL.Path)
		assert.Equal(t, "Bearer key", r.Header.Get("Authorization"))
		var body struct {
			Model              string            `json:"model"`
			Document           map[string]string `json:"document"`
			IncludeImageBase64 bool              `json:"include_image_base64"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, mistralOCRDefaultModel, body.Model)
		assert.Equal(t, "document_url", body.Document["type"])
		assert.True(t, strings.HasPrefix(body.Document["document_url"], "data:application/pdf;base64,"))
		assert.True(t, body.IncludeImageBase64)
		image := map[string]string{"id": "img-0.png", "image_base64": "data:image/png;base64," + tinyPNGBase64}
		_ = json.NewEncoder(w).Encode(map[string]any{"pages": []map[string]any{
			{"index": 0, "markdown": "Un ![img-0.png](img-0.png)", "images": []any{image}},
			{"index": 1, "markdown": "Deux ![img-0.png](img-0.png)", "images": []any{image}},
		}})
	})

	got, err := newTestMistralReader(server.URL).Read(context.Background(), &types.ReadRequest{
		FileContent: []byte("%PDF"), FileName: "scan.pdf", FileType: "pdf",
	})

	require.NoError(t, err)
	assert.Equal(t,
		"Un ![img-0.png](images/mistral-p0-img-0.png)\n\nDeux ![img-0.png](images/mistral-p1-img-0.png)",
		got.MarkdownContent)
	require.Len(t, got.ImageRefs, 2)
	assert.Equal(t, "image/png", got.ImageRefs[1].MimeType)
}

func TestMistralOCRReaderSendsImagesAsImageURL(t *testing.T) {
	allowLoopbackSSRF(t)
	server := newFakeMistral(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Document map[string]string `json:"document"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "image_url", body.Document["type"])
		assert.True(t, strings.HasPrefix(body.Document["image_url"], "data:image/jpeg;base64,"))
		_, _ = w.Write([]byte(`{"pages":[{"index":0,"markdown":"texte"}]}`))
	})

	got, err := newTestMistralReader(server.URL).Read(context.Background(), &types.ReadRequest{
		FileContent: []byte("img"), FileName: "photo.JPG",
	})

	require.NoError(t, err)
	assert.Contains(t, got.MarkdownContent, "texte")
}

func TestMistralOCRReaderRejectsUnsupportedTypeAndMissingKey(t *testing.T) {
	got, err := newTestMistralReader("http://unused").Read(context.Background(), &types.ReadRequest{
		FileContent: []byte("x"), FileName: "a.xlsx", FileType: "xlsx",
	})
	require.NoError(t, err)
	assert.Contains(t, got.Error, "xlsx")

	got, err = NewMistralOCRReader(nil).Read(context.Background(), &types.ReadRequest{FileContent: []byte("x")})
	require.NoError(t, err)
	assert.Contains(t, got.Error, "not configured")
}

func TestMistralOCRReaderReportsAPIError(t *testing.T) {
	allowLoopbackSSRF(t)
	server := newFakeMistral(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "quota exceeded", http.StatusTooManyRequests)
	})

	_, err := newTestMistralReader(server.URL).Read(context.Background(), &types.ReadRequest{
		FileContent: []byte("%PDF"), FileName: "scan.pdf", FileType: "pdf",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "429")
}

func TestPingMistralOCR(t *testing.T) {
	allowLoopbackSSRF(t)
	server := newFakeMistral(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(http.StatusUnauthorized)
		}
	})

	ok, reason := pingMistralOCRAt(server.URL, "good")
	assert.True(t, ok, reason)

	ok, reason = pingMistralOCRAt(server.URL, "bad")
	assert.False(t, ok)
	assert.Contains(t, reason, "non valide")

	ok, _ = PingMistralOCR(" ")
	assert.False(t, ok)
}

func TestDoclingAndMistralEnginesAreRegistered(t *testing.T) {
	for _, name := range []string{DoclingEngineName, MistralOCREngineName} {
		engine, ok := lookupEngine(name)
		require.True(t, ok, name)
		available, reason := engine.CheckAvailable(true, nil)
		assert.False(t, available, name)
		assert.NotEmpty(t, reason, name)
	}
}
