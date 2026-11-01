package asr

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/providers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestElevenLabsTranscriptionWire(t *testing.T) {
	allowLoopback(t)
	var path, key string
	fields := map[string]string{}
	var fileName string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, key = r.URL.Path, r.Header.Get("xi-api-key")
		_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		require.NoError(t, err)
		reader := multipart.NewReader(r.Body, params["boundary"])
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			require.NoError(t, err)
			data, _ := io.ReadAll(part)
			if part.FileName() != "" {
				fileName = part.FileName()
				continue
			}
			fields[part.FormName()] = string(data)
		}
		_, _ = w.Write([]byte(`{"language_code":"fra","text":" Bonjour à tous ",` +
			`"words":[{"text":"Bonjour","start":0.1,"end":0.6,"type":"word"},` +
			`{"text":"tous","start":0.8,"end":1.4,"type":"word"}]}`))
	}))
	t.Cleanup(server.Close)

	model, err := NewASR(&Config{
		Provider: providers.ElevenlabsID, BaseURL: server.URL + "/v1", ModelName: "scribe_v1", APIKey: "xi-test",
	})
	require.NoError(t, err)
	out, err := model.Transcribe(WithLanguage(context.Background(), "fr"), []byte("RIFF-audio"), "dictee.webm")
	require.NoError(t, err)

	assert.Equal(t, "/v1/speech-to-text", path)
	assert.Equal(t, "xi-test", key)
	assert.Equal(t, map[string]string{"model_id": "scribe_v1", "language_code": "fr"}, fields)
	assert.Equal(t, "dictee.webm", fileName)
	assert.Equal(t, "Bonjour à tous", out.Text)
	assert.InDelta(t, 1.4, out.Duration, 0.001)
}
