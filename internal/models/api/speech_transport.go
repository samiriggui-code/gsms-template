package api

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"strings"
)

// MaxSpeechBytes bounds one synthesized audio reply. A few minutes of mp3
// is a few megabytes; anything near this is not speech for one answer.
const MaxSpeechBytes = 20 << 20

// PostJSONForAudio sends one authenticated JSON request whose 2xx reply is
// audio, not JSON, and returns the bytes with their media type. A JSON or
// text reply on a 2xx is the vendor reporting an error in the body, and is
// returned as one.
func (e Endpoint) PostJSONForAudio(ctx context.Context, url string, body any) (*Speech, error) {
	req, _, err := e.NewRequest(ctx, url, body, false)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "audio/*")
	resp, err := e.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := ReadResponseCapped(resp.Body, MaxSpeechBytes)
	if err != nil {
		if errors.Is(err, ErrResponseTooLarge) {
			return nil, err
		}
		return nil, &TransportError{Op: "read response", Err: err}
	}
	contentType := resp.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)
	if strings.HasPrefix(mediaType, "application/json") || strings.HasPrefix(mediaType, "text/") {
		return nil, fmt.Errorf("speech reply is not audio: %s", truncate(string(raw), 300))
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("speech reply is empty")
	}
	return &Speech{Audio: raw, ContentType: mediaType}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// AudioContentType maps a requested audio format to its media type, for
// replies that do not name one. Unknown formats fall back to mp3, the
// default of every speech protocol in the catalog.
func AudioContentType(format string) string {
	f := strings.ToLower(format)
	switch {
	case strings.HasPrefix(f, "opus"), strings.HasPrefix(f, "ogg"):
		return "audio/ogg"
	case strings.HasPrefix(f, "wav"), strings.HasPrefix(f, "pcm"):
		return "audio/wav"
	case strings.HasPrefix(f, "aac"):
		return "audio/aac"
	case strings.HasPrefix(f, "flac"):
		return "audio/flac"
	default:
		return "audio/mpeg"
	}
}
