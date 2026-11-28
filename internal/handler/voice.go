package handler

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

// maxVoiceUpload bounds the multipart body of one dictation, a little above
// the service's own ceiling so the service reports the size in French.
const maxVoiceUpload = 11 << 20

// maxSpeechRequestBytes bounds the JSON body of one read-aloud request.
const maxSpeechRequestBytes = 256 << 10

// VoiceHandler serves dictation and reading aloud in the chat.
type VoiceHandler struct {
	svc interfaces.VoiceService
}

// NewVoiceHandler constructs the handler.
func NewVoiceHandler(svc interfaces.VoiceService) *VoiceHandler {
	return &VoiceHandler{svc: svc}
}

func (h *VoiceHandler) fail(c *gin.Context, err error, msg string) {
	if appErr, ok := errors.IsAppError(err); ok {
		_ = c.Error(appErr)
		return
	}
	logger.Error(c.Request.Context(), msg, err)
	_ = c.Error(errors.NewInternalServerError(msg))
}

// GetStatus reports what the chat may offer in the workspace.
func (h *VoiceHandler) GetStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "data": h.svc.Status(c.Request.Context())})
}

// Transcribe turns the uploaded recording (multipart field "audio") into text.
func (h *VoiceHandler) Transcribe(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxVoiceUpload)
	file, header, err := c.Request.FormFile("audio")
	if err != nil {
		_ = c.Error(errors.NewBadRequestError("Enregistrement manquant ou trop volumineux"))
		return
	}
	defer func() { _ = file.Close() }()
	audio, err := io.ReadAll(file)
	if err != nil {
		_ = c.Error(errors.NewBadRequestError("Enregistrement illisible"))
		return
	}
	name := filepath.Base(header.Filename)
	if name == "" || name == "." || !strings.Contains(name, ".") {
		name = "dictation.webm"
	}
	text, err := h.svc.Transcribe(c.Request.Context(), audio, name)
	if err != nil {
		h.fail(c, err, "Échec de la transcription")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"text": text}})
}

type speechRequest struct {
	Text string `json:"text" binding:"required"`
}

// Speak answers the audio of one text read aloud.
func (h *VoiceHandler) Speak(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSpeechRequestBytes)
	var req speechRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(errors.NewBadRequestError("Texte manquant"))
		return
	}
	out, err := h.svc.Speak(c.Request.Context(), req.Text)
	if err != nil {
		h.fail(c, err, "Échec de la synthèse vocale")
		return
	}
	if out.Truncated {
		c.Header("X-Speech-Truncated", "true")
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, out.ContentType, out.Audio)
}

type voicePreviewRequest struct {
	Voice string `json:"voice"`
}

// maxVoiceNameChars bounds a voice name or identifier, as the workspace setting does.
const maxVoiceNameChars = 100

// PreviewVoice reads a sample sentence with the given voice, before it is saved in the workspace settings.
func (h *VoiceHandler) PreviewVoice(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSpeechRequestBytes)
	var req voicePreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil || len([]rune(req.Voice)) > maxVoiceNameChars {
		_ = c.Error(errors.NewBadRequestError("Identifiant de voix invalide"))
		return
	}
	out, err := h.svc.Preview(c.Request.Context(), req.Voice)
	if err != nil {
		h.fail(c, err, "Échec de l'aperçu de la voix")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, out.ContentType, out.Audio)
}
