package interfaces

import (
	"context"

	"github.com/Tencent/WeKnora/internal/types"
)

// VoiceService serves dictation and reading aloud in the chat with the
// workspace's default ASR and TTS models. It keeps neither audio nor text.
type VoiceService interface {
	// Status reports what the chat may offer in the caller's workspace.
	Status(ctx context.Context) *types.VoiceStatus
	// Transcribe turns one dictation recording into text.
	Transcribe(ctx context.Context, audio []byte, fileName string) (string, error)
	// Speak reads one answer aloud.
	Speak(ctx context.Context, text string) (*types.VoiceSpeech, error)
}
