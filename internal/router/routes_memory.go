package router

import (
	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/handler"
)

// RegisterMemoryRoutes registers the personal long-term memory endpoints.
//
// There is no admin surface here and no subject parameter anywhere in the
// paths: the memory space is derived from the caller's principal, so these
// routes can only ever read or write the caller's own memories. That is why
// Viewer is the only role gate they need. An API key must be full-access,
// since a memory space belongs to a person and a scoped integration key has
// no business inheriting one.
func RegisterMemoryRoutes(r *gin.RouterGroup, memoryHandler *handler.MemoryHandler, g *rbacGuards) {
	if memoryHandler == nil {
		return
	}
	memoryGroup := g.apiKeyGroup(r.Group("/memory", g.Viewer()), apiKeyFullAccess())
	{
		memoryGroup.GET("/settings", memoryHandler.GetSettings)
		memoryGroup.PUT("/settings", memoryHandler.UpdateSettings)
		memoryGroup.GET("/items", memoryHandler.ListItems)
		memoryGroup.POST("/items", memoryHandler.CreateItem)
		memoryGroup.DELETE("/items", memoryHandler.Clear)
		memoryGroup.PUT("/items/:id", memoryHandler.UpdateItem)
		memoryGroup.DELETE("/items/:id", memoryHandler.DeleteItem)
		memoryGroup.POST("/items/:id/confirm", memoryHandler.ConfirmItem)
		memoryGroup.POST("/items/:id/reject", memoryHandler.RejectItem)
		memoryGroup.GET("/topics", memoryHandler.ListTopics)
		memoryGroup.DELETE("/topics/:id", memoryHandler.DeleteTopic)
		memoryGroup.POST("/topics/:id/promote", memoryHandler.PromoteTopic)
		memoryGroup.GET("/documents", memoryHandler.ListDocuments)
		memoryGroup.DELETE("/documents/:id", memoryHandler.DeleteDocument)
		memoryGroup.GET("/export", memoryHandler.Export)
		memoryGroup.POST("/consolidate", memoryHandler.Consolidate)

		// Layer 2. Themes of the caller's own memory.
		memoryGroup.GET("/themes", memoryHandler.ListThemes)
		memoryGroup.POST("/themes/rebuild", memoryHandler.RebuildThemes)
		// Layer 3. The caller's own long-term profile.
		memoryGroup.GET("/persona", memoryHandler.GetPersona)
		memoryGroup.PUT("/persona", memoryHandler.UpdatePersona)
		memoryGroup.POST("/persona/rebuild", memoryHandler.RebuildPersona)
		memoryGroup.DELETE("/persona", memoryHandler.DeletePersona)
		// Projects belong to the workspace: members read, admins change.
		memoryGroup.GET("/projects", memoryHandler.ListProjects)
		memoryGroup.GET("/projects/:id", memoryHandler.GetProject)
		memoryGroup.POST("/projects", g.Admin(), memoryHandler.CreateProject)
		memoryGroup.PUT("/projects/:id", g.Admin(), memoryHandler.UpdateProject)
		memoryGroup.DELETE("/projects/:id", g.Admin(), memoryHandler.DeleteProject)
		memoryGroup.POST("/projects/:id/rebuild", g.Admin(), memoryHandler.RebuildProjectBrief)
		memoryGroup.PUT("/projects/:id/sessions/:sessionId", g.Admin(), memoryHandler.LinkProjectSession)
		memoryGroup.DELETE("/projects/:id/sessions/:sessionId", g.Admin(), memoryHandler.UnlinkProjectSession)
	}

	// Shared scopes (team, agent) belong to the workspace, not to a person:
	// only admins review them. The scope is a path segment and the agent id a
	// query parameter; the service confines both to the caller's tenant.
	sharedGroup := g.apiKeyGroup(r.Group("/memory/shared", g.Admin()), apiKeyFullAccess())
	{
		sharedGroup.GET("/:scope/items", memoryHandler.ListSharedItems)
		sharedGroup.POST("/:scope/items", memoryHandler.CreateSharedItem)
		sharedGroup.PUT("/:scope/items/:id", memoryHandler.UpdateSharedItem)
		sharedGroup.DELETE("/:scope/items/:id", memoryHandler.DeleteSharedItem)
		sharedGroup.POST("/:scope/items/:id/confirm", memoryHandler.ConfirmSharedItem)
		sharedGroup.POST("/:scope/items/:id/reject", memoryHandler.RejectSharedItem)
		sharedGroup.GET("/:scope/themes", memoryHandler.ListSharedThemes)
		sharedGroup.POST("/:scope/themes/rebuild", memoryHandler.RebuildSharedThemes)
		sharedGroup.GET("/:scope/persona", memoryHandler.GetSharedPersona)
		sharedGroup.PUT("/:scope/persona", memoryHandler.UpdateSharedPersona)
		sharedGroup.POST("/:scope/persona/rebuild", memoryHandler.RebuildSharedPersona)
		sharedGroup.DELETE("/:scope/persona", memoryHandler.DeleteSharedPersona)
	}
}
