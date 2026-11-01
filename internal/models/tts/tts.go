// Package tts reads text aloud through a configured text-to-speech model.
// It mirrors package asr: the catalog resolves the vendor, the protocol and
// the URL, and this package knows no vendor names.
package tts

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/models"
	"github.com/Tencent/WeKnora/internal/models/api"
	"github.com/Tencent/WeKnora/internal/models/api/elevenlabs"
	"github.com/Tencent/WeKnora/internal/models/api/openaispeech"
	modelruntime "github.com/Tencent/WeKnora/internal/models/runtime"
	"github.com/Tencent/WeKnora/internal/types"
	secutils "github.com/Tencent/WeKnora/internal/utils"
)

// Speech is synthesized audio.
type Speech struct {
	Audio       []byte
	ContentType string
}

// TTS defines the interface for text-to-speech model operations.
type TTS interface {
	// Synthesize reads text aloud with the given voice; an empty voice uses
	// the vendor's default.
	Synthesize(ctx context.Context, text, voice string) (*Speech, error)
	// MaxInputChars is the vendor's documented ceiling on one text, 0 when
	// it documents none.
	MaxInputChars() int

	GetModelName() string
	GetModelID() string
}

// Config holds the configuration needed to create a TTS instance.
type Config struct {
	Source    types.ModelSource
	BaseURL   string
	ModelName string
	APIKey    string
	ModelID   string
	// Provider is the vendor id stored on the row; empty detects it from
	// BaseURL.
	Provider      string
	Spec          *types.ModelSpecOverride
	ExtraConfig   map[string]string
	CustomHeaders map[string]string
}

// ConfigFromModel builds a Config from a model row.
func ConfigFromModel(m *types.Model) *Config {
	if m == nil {
		return nil
	}
	return &Config{
		ModelID:       m.ID,
		APIKey:        m.Parameters.APIKey,
		BaseURL:       m.Parameters.BaseURL,
		ModelName:     m.Name,
		Source:        m.Source,
		Provider:      m.Parameters.Provider,
		Spec:          m.Parameters.Spec,
		ExtraConfig:   m.Parameters.ExtraConfig,
		CustomHeaders: m.Parameters.CustomHeaders,
	}
}

// NewTTS resolves the catalog and returns the protocol client for the
// configured model.
func NewTTS(config *Config) (TTS, error) {
	if config == nil {
		return nil, fmt.Errorf("tts config is nil")
	}
	if strings.TrimSpace(config.ModelName) == "" {
		return nil, fmt.Errorf("model name is required")
	}
	resolved, err := modelruntime.Resolve(modelruntime.Ref{
		Provider:  config.Provider,
		Model:     config.ModelName,
		BaseURL:   config.BaseURL,
		ModelType: types.ModelTypeTTS,
		Extra:     config.ExtraConfig,
		Override:  config.Spec,
	})
	if err != nil {
		return nil, err
	}
	if !resolved.Vendor.SupportsType(types.ModelTypeTTS) {
		return nil, fmt.Errorf("%s does not offer text to speech in this build", resolved.Vendor.Name)
	}
	if err := validateBaseURL(resolved.BaseURL); err != nil {
		return nil, err
	}
	settings := resolved.Speech
	if voice := strings.TrimSpace(config.ExtraConfig[models.ExtraVoice]); voice != "" {
		settings.DefaultVoice = voice
	}
	endpoint, err := resolved.Endpoint(types.ModelTypeTTS, modelruntime.Connection{
		ModelID:     config.ModelID,
		Credentials: api.Credentials{APIKey: config.APIKey},
		Headers:     config.CustomHeaders,
		Extra:       config.ExtraConfig,
		Client:      newHTTPClient(time.Duration(settings.RequestTimeout) * time.Second),
	})
	if err != nil {
		return nil, err
	}
	if endpoint.URL != "" {
		if err := validateBaseURL(endpoint.URL); err != nil {
			return nil, err
		}
	}

	var client api.Synthesizer
	switch resolved.SpeechAPI {
	case api.SpeechOpenAI:
		client = openaispeech.New(openaispeech.Config{Endpoint: endpoint, Settings: settings})
	case api.SpeechElevenLabs:
		client = elevenlabs.NewSpeech(elevenlabs.SpeechConfig{Endpoint: endpoint, Settings: settings})
	default:
		return nil, fmt.Errorf("unsupported speech api %q for provider %s", resolved.SpeechAPI, resolved.Vendor.ID)
	}
	return &protocolTTS{
		inner:     client,
		maxChars:  settings.MaxInputChars,
		modelName: config.ModelName,
		modelID:   config.ModelID,
	}, nil
}

type protocolTTS struct {
	inner     api.Synthesizer
	maxChars  int
	modelName string
	modelID   string
}

func (p *protocolTTS) Synthesize(ctx context.Context, text, voice string) (*Speech, error) {
	out, err := p.inner.Synthesize(ctx, api.SpeechRequest{Text: text, Voice: voice})
	if err != nil {
		return nil, err
	}
	return &Speech{Audio: out.Audio, ContentType: out.ContentType}, nil
}

func (p *protocolTTS) MaxInputChars() int   { return p.maxChars }
func (p *protocolTTS) GetModelName() string { return p.modelName }
func (p *protocolTTS) GetModelID() string   { return p.modelID }

func validateBaseURL(baseURL string) error {
	if baseURL == "" {
		return nil
	}
	if err := secutils.ValidateURLForSSRF(baseURL); err != nil {
		return fmt.Errorf("base URL SSRF check failed: %w", err)
	}
	return nil
}

func newHTTPClient(timeout time.Duration) *http.Client {
	cfg := secutils.DefaultSSRFSafeHTTPClientConfig()
	cfg.Timeout = timeout
	return secutils.NewSSRFSafeHTTPClient(cfg)
}
