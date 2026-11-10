// Package elevenlabs implements ElevenLabs' speech APIs.
//
// Text to speech is a JSON POST to {base}/text-to-speech/{voice_id} carrying
// text and model_id, with the audio format in the output_format query
// parameter; it answers the audio bytes.
// https://elevenlabs.io/docs/api-reference/text-to-speech/convert
//
// Speech to text is a multipart POST to {base}/speech-to-text carrying
// model_id and file, with an optional language_code (ISO-639-1 or -3) and
// diarize; it answers {language_code, text, words}, each word carrying a
// speaker_id when diarize was set.
// https://elevenlabs.io/docs/api-reference/speech-to-text/convert
//
// Both authenticate with the xi-api-key header, which the vendor definition
// sets.
package elevenlabs

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/Tencent/WeKnora/internal/models/api"
)

// SpeechConfig is everything the text-to-speech client needs.
type SpeechConfig struct {
	Endpoint api.Endpoint
	Settings api.SpeechSettings
}

// SpeechClient talks ElevenLabs text to speech to one endpoint.
type SpeechClient struct {
	cfg SpeechConfig
}

// NewSpeech builds a text-to-speech client.
func NewSpeech(cfg SpeechConfig) *SpeechClient { return &SpeechClient{cfg: cfg} }

// URL is the golden-test entry point: the request URL for a voice.
func (c *SpeechClient) URL(voice string) string {
	voice = strings.TrimSpace(voice)
	if voice == "" {
		voice = c.cfg.Settings.DefaultVoice
	}
	ep := c.cfg.Endpoint
	if ep.URL != "" {
		return ep.Resolve("")
	}
	path := strings.TrimRight(c.cfg.Settings.Path, "/") + "/" + url.PathEscape(voice)
	target := ep.Resolve(path)
	if format := c.cfg.Settings.ResponseFormat; format != "" {
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		target += sep + "output_format=" + url.QueryEscape(format)
	}
	return target
}

type speechRequest struct {
	Text    string `json:"text"`
	ModelID string `json:"model_id"`
}

// Synthesize reads one text aloud.
func (c *SpeechClient) Synthesize(ctx context.Context, req api.SpeechRequest) (*api.Speech, error) {
	if strings.TrimSpace(req.Text) == "" {
		return nil, fmt.Errorf("speech text is empty")
	}
	if limit := c.cfg.Settings.MaxInputChars; limit > 0 && utf8.RuneCountInString(req.Text) > limit {
		return nil, fmt.Errorf("speech text exceeds %d characters", limit)
	}
	voice := strings.TrimSpace(req.Voice)
	if voice == "" && c.cfg.Settings.DefaultVoice == "" {
		return nil, fmt.Errorf("an ElevenLabs voice id is required")
	}
	out, err := c.cfg.Endpoint.PostJSONForAudio(ctx, c.URL(voice), speechRequest{
		Text: req.Text, ModelID: c.cfg.Endpoint.Model,
	})
	if err != nil {
		return nil, err
	}
	if out.ContentType == "" || out.ContentType == "application/octet-stream" {
		out.ContentType = api.AudioContentType(c.cfg.Settings.ResponseFormat)
	}
	return out, nil
}

// TranscriptionConfig is everything the speech-to-text client needs.
type TranscriptionConfig struct {
	Endpoint api.Endpoint
	Settings api.TranscriptionsSettings
	Retry    api.RetryPolicy
}

// TranscriptionClient talks ElevenLabs speech to text to one endpoint.
type TranscriptionClient struct {
	cfg TranscriptionConfig
}

// NewTranscription builds a speech-to-text client.
func NewTranscription(cfg TranscriptionConfig) *TranscriptionClient {
	return &TranscriptionClient{cfg: cfg}
}

func (c *TranscriptionClient) url() string {
	if c.cfg.Endpoint.URL != "" {
		return c.cfg.Endpoint.Resolve("")
	}
	path := c.cfg.Settings.Path
	if strings.HasSuffix(strings.TrimRight(c.cfg.Endpoint.BaseURL, "/"), path) {
		path = ""
	}
	return c.cfg.Endpoint.Resolve(path)
}

// FormFields is the golden-test entry point: the text parts of the form, in
// the order they are written.
func (c *TranscriptionClient) FormFields(language string) []api.FormField {
	fields := []api.FormField{{Name: "model_id", Value: c.cfg.Endpoint.Model}}
	if language != "" && c.cfg.Settings.LanguageParam == api.LanguageForm {
		fields = append(fields, api.FormField{Name: "language_code", Value: language})
	}
	if c.cfg.Settings.Diarize {
		fields = append(fields, api.FormField{Name: "diarize", Value: "true"})
	}
	return fields
}

type transcriptionResponse struct {
	// Text is a pointer because its absence is an error, not silence.
	Text   *string             `json:"text"`
	Words  []transcriptionWord `json:"words"`
	Detail any                 `json:"detail"`
}

// Transcribe sends one audio file.
func (c *TranscriptionClient) Transcribe(
	ctx context.Context, req api.TranscriptionRequest,
) (*api.Transcription, error) {
	body, contentType, err := api.EncodeMultipart(c.FormFields(req.Language), api.FormFile{
		Field: "file", FileName: req.FileName, Data: req.Audio,
	})
	if err != nil {
		return nil, err
	}
	var decoded transcriptionResponse
	err = c.cfg.Endpoint.PostMultipartWithRetry(
		ctx, c.url(), body, contentType, &decoded, c.cfg.Retry, "transcription",
	)
	if err != nil {
		return nil, err
	}
	if decoded.Text == nil {
		if decoded.Detail != nil {
			return nil, fmt.Errorf("transcription reply carries no text: %v", decoded.Detail)
		}
		return nil, fmt.Errorf("transcription reply carries no text")
	}
	out := &api.Transcription{Text: strings.TrimSpace(*decoded.Text)}
	for _, w := range decoded.Words {
		if w.End > out.Duration {
			out.Duration = w.End
		}
	}
	out.Segments = speakerTurns(decoded.Words)
	return out, nil
}

type transcriptionWord struct {
	Text      string  `json:"text"`
	Start     float64 `json:"start"`
	End       float64 `json:"end"`
	Type      string  `json:"type"`
	SpeakerID string  `json:"speaker_id"`
}

// maxTurnSeconds splits a long monologue so each segment stays a readable
// paragraph that points to a short stretch of the audio.
const maxTurnSeconds = 60

// speakerTurns groups the words into one segment per speaker turn. Spacing
// entries keep the words apart; audio events ("(rires)") are kept as text.
// Without speaker labels there are no turns and the plain transcript stands.
func speakerTurns(words []transcriptionWord) []api.TranscriptionSegment {
	var (
		turns []api.TranscriptionSegment
		cur   *api.TranscriptionSegment
		text  strings.Builder
	)
	flush := func() {
		if cur == nil {
			return
		}
		cur.Text = strings.Join(strings.Fields(text.String()), " ")
		if cur.Text != "" {
			turns = append(turns, *cur)
		}
		cur = nil
		text.Reset()
	}
	labelled := false
	for _, w := range words {
		if w.SpeakerID != "" {
			labelled = true
		}
		if w.Type == "spacing" {
			if cur != nil {
				text.WriteString(" ")
			}
			continue
		}
		if cur != nil && (w.SpeakerID != cur.Speaker || w.End-cur.Start > maxTurnSeconds) {
			flush()
		}
		if cur == nil {
			cur = &api.TranscriptionSegment{Start: w.Start, Speaker: w.SpeakerID}
		}
		text.WriteString(w.Text)
		cur.End = w.End
	}
	flush()
	if !labelled {
		return nil
	}
	return turns
}
