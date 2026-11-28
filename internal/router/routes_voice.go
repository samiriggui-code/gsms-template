package router

import (
	"github.com/Tencent/WeKnora/internal/handler"
	"github.com/gin-gonic/gin"
)

// RegisterVoiceRoutes registers dictation and reading aloud for the chat.
// Any member who can chat may use them; the workspace settings decide
// whether they are on. API keys need the voice capability, since each call
// is billed by the voice provider.
func RegisterVoiceRoutes(r *gin.RouterGroup, h *handler.VoiceHandler, g *rbacGuards) {
	if h == nil {
		return
	}
	group := g.apiKeyGroup(r.Group("/voice"), apiKeyVoice(apiKeyFullAccess()))
	{
		group.GET("/status", g.Viewer(), h.GetStatus)
		group.POST("/transcriptions", g.Viewer(), h.Transcribe)
		group.POST("/speech", g.Viewer(), h.Speak)
		// Aperçu d'une voix avant de l'enregistrer : réservé à ceux qui modifient les réglages de l'espace.
		group.POST("/preview", g.Admin(), h.PreviewVoice)
	}
}
