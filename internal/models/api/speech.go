package api

import "context"

// SpeechAPI names a text-to-speech wire protocol. Like TranscriptionAPI it
// is its own type, so no other modality's value validates.
type SpeechAPI string

// The speech protocols WeKnora speaks.
const (
	// SpeechOpenAI is POST {base}/audio/speech with a JSON body carrying
	// model, input, voice and response_format, answering the audio bytes.
	SpeechOpenAI SpeechAPI = "openai-speech"
	// SpeechElevenLabs is POST {base}/text-to-speech/{voice_id} with a JSON
	// body carrying text and model_id, answering the audio bytes; the format
	// goes in the output_format query parameter.
	SpeechElevenLabs SpeechAPI = "elevenlabs-tts"
)

// Known reports whether the value names a protocol this build implements.
func (a SpeechAPI) Known() bool {
	return a == SpeechOpenAI || a == SpeechElevenLabs
}

// SpeechRequest is one text to read aloud.
type SpeechRequest struct {
	Text string
	// Voice is the vendor's voice name or id; empty uses the resolved
	// default voice.
	Voice string
}

// Speech is what a protocol client returns.
type Speech struct {
	Audio []byte
	// ContentType is the audio media type the vendor answered with, or the
	// one its format implies when the reply does not say.
	ContentType string
}

// Synthesizer turns one text into audio.
type Synthesizer interface {
	Synthesize(ctx context.Context, req SpeechRequest) (*Speech, error)
}
