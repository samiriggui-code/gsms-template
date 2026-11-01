// Package providers registers ElevenLabs, a speech vendor.
//
// Facts (https://elevenlabs.io/docs/api-reference):
//   - every endpoint lives under https://api.elevenlabs.io/v1 and
//     authenticates with the xi-api-key header;
//   - text to speech is POST /text-to-speech/{voice_id} with {text,
//     model_id}; the audio format is the output_format query parameter,
//     mp3_44100_128 by default. There is no default voice: the voice id is
//     part of the path, so the workspace must name one;
//   - eleven_multilingual_v2 takes up to 10,000 characters per request, the
//     flash and turbo v2.5 models 40,000; the vendor-level ceiling is the
//     lower one;
//   - speech to text is POST /speech-to-text, a multipart form with model_id
//     (scribe_v1) and file, an optional language_code, and diarize=true to
//     label each word with a speaker_id;
//   - there are no chat, embedding or rerank APIs.
package providers

import (
	_ "embed"

	"github.com/Tencent/WeKnora/internal/models"
	"github.com/Tencent/WeKnora/internal/models/api"
	"github.com/Tencent/WeKnora/internal/types"
)

//go:embed assets/elevenlabs.svg
var elevenlabsIcon []byte

// ElevenlabsID is the provider identifier stored on model rows.
const ElevenlabsID = "elevenlabs"

// ElevenlabsBaseURL is the documented first-party endpoint.
const ElevenlabsBaseURL = "https://api.elevenlabs.io/v1"

func newElevenlabsProvider() *Definition {
	return &Definition{
		ID:          ElevenlabsID,
		Name:        "ElevenLabs",
		Description: "eleven_multilingual_v2, eleven_flash_v2_5, scribe_v1 (speech only)",
		Descriptions: map[string]string{
			"fr-FR": "eleven_multilingual_v2, eleven_flash_v2_5, scribe_v1 (voix uniquement)",
		},
		Website:          "https://elevenlabs.io",
		Icon:             elevenlabsIcon,
		API:              api.APIOpenAICompletions,
		TranscriptionAPI: api.TranscriptionElevenLabs,
		SpeechAPI:        api.SpeechElevenLabs,
		Order:            95,
		RequiresAuth:     true,
		Auth:             AuthXIAPIKey,
		URLPatterns:      []string{"api.elevenlabs.io"},
		DefaultBaseURLs: map[types.ModelType]string{
			types.ModelTypeASR: ElevenlabsBaseURL,
			types.ModelTypeTTS: ElevenlabsBaseURL,
		},
		ModelTypes: []types.ModelType{
			types.ModelTypeASR,
			types.ModelTypeTTS,
		},
		ExtraFields: []ExtraField{{
			Key:         models.ExtraVoice,
			Label:       "Default voice id",
			Labels:      map[string]string{"fr-FR": "Identifiant de voix par défaut", "zh-CN": "默认音色 ID"},
			Type:        "string",
			Placeholder: "voice id from the ElevenLabs voice library, e.g. JBFqnCBsd6RMkjVDRZzb",
			Placeholders: map[string]string{
				"fr-FR": "identifiant de la bibliothèque de voix ElevenLabs, ex. JBFqnCBsd6RMkjVDRZzb",
				"zh-CN": "ElevenLabs 音色库中的音色 ID，例如 JBFqnCBsd6RMkjVDRZzb",
			},
			ModelTypes: []types.ModelType{types.ModelTypeTTS},
		}},
		Compat: VendorCompat{
			Transcriptions: api.TranscriptionsCompat{
				Path:          api.Ptr("/speech-to-text"),
				LanguageParam: api.Ptr(api.LanguageForm),
				// Scribe labels every word with a speaker_id when asked; the
				// transcript then says who speaks.
				Diarize: api.Ptr(true),
			},
			Speech: api.SpeechCompat{
				Path:           api.Ptr("/text-to-speech"),
				DefaultVoice:   api.Ptr(""),
				ResponseFormat: api.Ptr("mp3_44100_128"),
				MaxInputChars:  api.Ptr(10000),
			},
		},
	}
}
