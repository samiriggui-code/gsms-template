package api

// SpeechCompat is the overlay form (every field optional) of the
// text-to-speech settings. JSON keys are the names used in models.json.
type SpeechCompat struct {
	API  *SpeechAPI `json:"api,omitempty"`
	Path *string    `json:"path,omitempty"`
	// DefaultVoice is sent when the request names no voice. OpenAI requires
	// a voice; ElevenLabs takes it in the path.
	DefaultVoice *string `json:"default_voice,omitempty"`
	// ResponseFormat is the audio format asked for: response_format for
	// OpenAI ("mp3"), output_format for ElevenLabs ("mp3_44100_128").
	ResponseFormat *string `json:"response_format,omitempty"`
	// MaxInputChars is the documented ceiling on the text of one request.
	MaxInputChars  *int `json:"max_input_chars,omitempty"`
	RequestTimeout *int `json:"request_timeout_seconds,omitempty"`
	// UnsupportedReason marks a model this build cannot call.
	UnsupportedReason *string `json:"unsupported_reason,omitempty"`
}

// SpeechSettings is the resolved (fully defaulted) form.
type SpeechSettings struct {
	API            SpeechAPI
	Path           string
	DefaultVoice   string
	ResponseFormat string
	// MaxInputChars refuses a text the vendor would reject anyway, before
	// sending it; 0 leaves the check to the vendor.
	MaxInputChars int
	// RequestTimeout caps one request, in seconds.
	RequestTimeout int
	// UnsupportedReason is set where a vendor's speech models, or some of
	// them, cannot be called by this build.
	UnsupportedReason string
}

// DefaultSpeech is the protocol baseline: OpenAI's /audio/speech, mp3, with
// the voice every OpenAI-compatible server in the catalog knows. Speech is
// short, so the deadline is a minute.
func DefaultSpeech() SpeechSettings {
	return SpeechSettings{
		Path:           "/audio/speech",
		DefaultVoice:   "alloy",
		ResponseFormat: "mp3",
		RequestTimeout: 60,
	}
}
