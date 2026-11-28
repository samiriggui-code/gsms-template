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
	// Preview reads a short sample sentence with the given voice (empty: the model's default voice), so an
	// administrator hears a voice before saving it in the workspace settings. Works even when reading aloud is off.
	Preview(ctx context.Context, voice string) (*types.VoiceSpeech, error)
}
