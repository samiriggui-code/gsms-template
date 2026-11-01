package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/application/service/memory"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
)

// Memory layer 2: projects (briefs kept up to date from linked conversations)
// and automatic themes. Projects belong to the workspace; reads are open to
// members, changes to admins.

func (h *MemoryHandler) failScenes(c *gin.Context, err error, message string) {
	switch {
	case errors.Is(err, memory.ErrProjectsDisabled), errors.Is(err, memory.ErrThemesDisabled),
		errors.Is(err, memory.ErrPersonaDisabled):
		_ = c.Error(apperrors.NewBadRequestError(err.Error()))
	case errors.Is(err, memory.ErrProjectNotFound):
		_ = c.Error(apperrors.NewNotFoundError("project not found"))
	case errors.Is(err, memory.ErrProjectInvalid):
		_ = c.Error(apperrors.NewValidationError("project name is required"))
	case errors.Is(err, memory.ErrAgentHasProject):
		_ = c.Error(apperrors.NewConflictError(err.Error()))
	default:
		h.failShared(c, err, message)
	}
}

// ListProjects lists the workspace's projects.
func (h *MemoryHandler) ListProjects(c *gin.Context) {
	projects, err := h.memoryService.ListProjects(c.Request.Context())
	if err != nil {
		h.failScenes(c, err, "Failed to list projects")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": projects})
}

// GetProject returns one project and its linked conversation ids.
func (h *MemoryHandler) GetProject(c *gin.Context) {
	project, sessions, err := h.memoryService.GetProject(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.failScenes(c, err, "Failed to load project")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"project": project, "session_ids": sessions}})
}

// CreateProject adds a project.
func (h *MemoryHandler) CreateProject(c *gin.Context) {
	var req types.MemoryProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewValidationError("Invalid request data").WithDetails(err.Error()))
		return
	}
	project, err := h.memoryService.CreateProject(c.Request.Context(), &req)
	if err != nil {
		h.failScenes(c, err, "Failed to create project")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": project})
}

// UpdateProject edits a project, including its brief when sent.
func (h *MemoryHandler) UpdateProject(c *gin.Context) {
	var req types.MemoryProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewValidationError("Invalid request data").WithDetails(err.Error()))
		return
	}
	project, err := h.memoryService.UpdateProject(c.Request.Context(), c.Param("id"), &req)
	if err != nil {
		h.failScenes(c, err, "Failed to update project")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": project})
}

// DeleteProject removes a project; its conversations are kept.
func (h *MemoryHandler) DeleteProject(c *gin.Context) {
	if err := h.memoryService.DeleteProject(c.Request.Context(), c.Param("id")); err != nil {
		h.failScenes(c, err, "Failed to delete project")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LinkProjectSession attaches a conversation to a project.
func (h *MemoryHandler) LinkProjectSession(c *gin.Context) {
	if err := h.memoryService.LinkProjectSession(c.Request.Context(), c.Param("id"), c.Param("sessionId")); err != nil {
		h.failScenes(c, err, "Failed to link conversation")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// UnlinkProjectSession detaches a conversation from a project.
func (h *MemoryHandler) UnlinkProjectSession(c *gin.Context) {
	err := h.memoryService.UnlinkProjectSession(c.Request.Context(), c.Param("id"), c.Param("sessionId"))
	if err != nil {
		h.failScenes(c, err, "Failed to unlink conversation")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// RebuildProjectBrief queues a brief rewritten from all linked conversations.
func (h *MemoryHandler) RebuildProjectBrief(c *gin.Context) {
	if err := h.memoryService.RebuildProjectBrief(c.Request.Context(), c.Param("id")); err != nil {
		h.failScenes(c, err, "Failed to rebuild project brief")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// ListThemes returns the themes of the caller's own memory.
func (h *MemoryHandler) ListThemes(c *gin.Context) {
	themes, err := h.memoryService.ListThemes(c.Request.Context())
	if err != nil {
		h.failScenes(c, err, "Failed to list themes")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": themes})
}

// RebuildThemes regroups the caller's own memory now.
func (h *MemoryHandler) RebuildThemes(c *gin.Context) {
	if err := h.memoryService.RebuildThemes(c.Request.Context(), false); err != nil {
		h.failScenes(c, err, "Failed to rebuild themes")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// ListSharedThemes returns the team scope's themes; only the workspace scope has themes.
func (h *MemoryHandler) ListSharedThemes(c *gin.Context) {
	if c.Param("scope") != types.MemoryScopeWorkspace {
		_ = c.Error(apperrors.NewBadRequestError("only the workspace scope has themes"))
		return
	}
	themes, err := h.memoryService.ListSharedThemes(c.Request.Context())
	if err != nil {
		h.failScenes(c, err, "Failed to list themes")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": themes})
}

// RebuildSharedThemes regroups the team scope now.
func (h *MemoryHandler) RebuildSharedThemes(c *gin.Context) {
	if c.Param("scope") != types.MemoryScopeWorkspace {
		_ = c.Error(apperrors.NewBadRequestError("only the workspace scope has themes"))
		return
	}
	if err := h.memoryService.RebuildThemes(c.Request.Context(), true); err != nil {
		h.failScenes(c, err, "Failed to rebuild themes")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
