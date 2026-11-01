// Package openaispeech implements the text-to-speech shape OpenAI defined
// and the compatible servers copied: a JSON POST to {base}/audio/speech
// carrying model, input, voice and response_format, answering the audio
// bytes.
//
// https://developers.openai.com/api/reference/resources/audio/subresources/speech/methods/create
package openaispeech

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Tencent/WeKnora/internal/models/api"
)

// Config is everything the client needs, already resolved by the api.
type Config struct {
	Endpoint api.Endpoint
	Settings api.SpeechSettings
}

// Client talks the OpenAI speech shape to one endpoint.
type Client struct {
	cfg Config
}

// New builds a client.
func New(cfg Config) *Client { return &Client{cfg: cfg} }

func (c *Client) url() string {
	if c.cfg.Endpoint.URL != "" {
		return c.cfg.Endpoint.Resolve("")
	}
	path := c.cfg.Settings.Path
	if strings.HasSuffix(strings.TrimRight(c.cfg.Endpoint.BaseURL, "/"), path) {
		path = ""
	}
	return c.cfg.Endpoint.Resolve(path)
}

type request struct {
	Model          string `json:"model"`
	Input          string `json:"input"`
	Voice          string `json:"voice"`
	ResponseFormat string `json:"response_format,omitempty"`
}

// Body is the golden-test entry point: the JSON body sent for a request.
func (c *Client) Body(req api.SpeechRequest) any {
	voice := strings.TrimSpace(req.Voice)
	if voice == "" {
		voice = c.cfg.Settings.DefaultVoice
	}
	return request{
		Model:          c.cfg.Endpoint.Model,
		Input:          req.Text,
		Voice:          voice,
		ResponseFormat: c.cfg.Settings.ResponseFormat,
	}
}

// Synthesize reads one text aloud.
func (c *Client) Synthesize(ctx context.Context, req api.SpeechRequest) (*api.Speech, error) {
	if strings.TrimSpace(req.Text) == "" {
		return nil, fmt.Errorf("speech text is empty")
	}
	if limit := c.cfg.Settings.MaxInputChars; limit > 0 && utf8.RuneCountInString(req.Text) > limit {
		return nil, fmt.Errorf("speech text exceeds %d characters", limit)
	}
	out, err := c.cfg.Endpoint.PostJSONForAudio(ctx, c.url(), c.Body(req))
	if err != nil {
		return nil, err
	}
	if out.ContentType == "" || out.ContentType == "application/octet-stream" {
		out.ContentType = api.AudioContentType(c.cfg.Settings.ResponseFormat)
	}
	return out, nil
}
