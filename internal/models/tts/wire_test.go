package tts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/providers"
	secutils "github.com/Tencent/WeKnora/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func allowLoopback(t *testing.T) {
	t.Helper()
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	secutils.ResetSSRFWhitelistForTest()
	t.Cleanup(secutils.ResetSSRFWhitelistForTest)
}

type request struct {
	path   string
	query  string
	auth   string
	xiKey  string
	accept string
	body   map[string]any
}

// upstream records the request and answers with fake mp3 bytes, or with the
// given JSON body and status when one is set.
func upstream(t *testing.T, status int, jsonBody string) (string, *request) {
	t.Helper()
	allowLoopback(t)
	got := &request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.path, got.query = r.URL.Path, r.URL.RawQuery
		got.auth, got.xiKey = r.Header.Get("Authorization"), r.Header.Get("xi-api-key")
		got.accept = r.Header.Get("Accept")
		require.NoError(t, json.NewDecoder(r.Body).Decode(&got.body))
		if jsonBody != "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(jsonBody))
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("ID3fake-mp3"))
	}))
	t.Cleanup(server.Close)
	return server.URL, got
}

func TestOpenAISpeechWire(t *testing.T) {
	base, got := upstream(t, 0, "")
	model, err := NewTTS(&Config{
		Provider: providers.OpenaiID, BaseURL: base + "/v1", ModelName: "gpt-4o-mini-tts", APIKey: "sk-test",
	})
	require.NoError(t, err)
	assert.Equal(t, 4096, model.MaxInputChars())

	out, err := model.Synthesize(context.Background(), "Bonjour", "")
	require.NoError(t, err)
	assert.Equal(t, []byte("ID3fake-mp3"), out.Audio)
	assert.Equal(t, "audio/mpeg", out.ContentType)
	assert.Equal(t, "/v1/audio/speech", got.path)
	assert.Equal(t, "Bearer sk-test", got.auth)
	assert.Equal(t, map[string]any{
		"model": "gpt-4o-mini-tts", "input": "Bonjour", "voice": "alloy", "response_format": "mp3",
	}, got.body)

	_, err = model.Synthesize(context.Background(), "Bonjour", "nova")
	require.NoError(t, err)
	assert.Equal(t, "nova", got.body["voice"])
}

func TestGenericSpeechUsesOpenAIShape(t *testing.T) {
	base, got := upstream(t, 0, "")
	model, err := NewTTS(&Config{Provider: providers.GenericID, BaseURL: base + "/v1", ModelName: "kokoro"})
	require.NoError(t, err)
	_, err = model.Synthesize(context.Background(), "Salut", "af_bella")
	require.NoError(t, err)
	assert.Equal(t, "/v1/audio/speech", got.path)
	assert.Equal(t, "af_bella", got.body["voice"])
}

func TestElevenLabsSpeechWire(t *testing.T) {
	base, got := upstream(t, 0, "")
	model, err := NewTTS(&Config{
		Provider: providers.ElevenlabsID, BaseURL: base + "/v1", ModelName: "eleven_multilingual_v2", APIKey: "xi-test",
	})
	require.NoError(t, err)

	_, err = model.Synthesize(context.Background(), "Bonjour", "")
	require.ErrorContains(t, err, "voice id is required")

	out, err := model.Synthesize(context.Background(), "Bonjour", "JBFqnCBsd6RMkjVDRZzb")
	require.NoError(t, err)
	assert.Equal(t, "audio/mpeg", out.ContentType)
	assert.Equal(t, "/v1/text-to-speech/JBFqnCBsd6RMkjVDRZzb", got.path)
	assert.Equal(t, "output_format=mp3_44100_128", got.query)
	assert.Equal(t, "xi-test", got.xiKey)
	assert.Empty(t, got.auth)
	assert.Equal(t, map[string]any{"text": "Bonjour", "model_id": "eleven_multilingual_v2"}, got.body)
}

func TestSpeechRefusesJSONReplyAndLongText(t *testing.T) {
	base, _ := upstream(t, http.StatusOK, `{"error":"quota"}`)
	model, err := NewTTS(&Config{Provider: providers.OpenaiID, BaseURL: base + "/v1", ModelName: "tts-1"})
	require.NoError(t, err)
	_, err = model.Synthesize(context.Background(), "Bonjour", "")
	require.ErrorContains(t, err, "not audio")

	long := make([]rune, 4097)
	for i := range long {
		long[i] = 'a'
	}
	_, err = model.Synthesize(context.Background(), string(long), "")
	require.ErrorContains(t, err, "exceeds 4096 characters")
}

func TestSpeechSurfacesVendorError(t *testing.T) {
	base, _ := upstream(t, http.StatusUnauthorized, `{"detail":{"message":"invalid api key"}}`)
	model, err := NewTTS(&Config{
		Provider: providers.ElevenlabsID, BaseURL: base + "/v1", ModelName: "eleven_flash_v2_5",
	})
	require.NoError(t, err)
	_, err = model.Synthesize(context.Background(), "Bonjour", "voice")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
}

func TestVendorWithoutSpeechIsRefused(t *testing.T) {
	_, err := NewTTS(&Config{Provider: "jina", ModelName: "jina-embeddings-v3"})
	require.ErrorContains(t, err, "does not offer text to speech")
}
