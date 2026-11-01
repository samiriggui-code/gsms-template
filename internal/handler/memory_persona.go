package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
)

// Memory layer 3: a person's long-term profile, and the team's operating
// doctrine. A person reads and edits their own profile; only admins handle
// the team's doctrine, which lives under the shared routes.

// GetPersona returns the caller's profile; data is null when none was written yet.
func (h *MemoryHandler) GetPersona(c *gin.Context) {
	h.getPersona(c, false)
}

// UpdatePersona replaces the caller's profile by hand.
func (h *MemoryHandler) UpdatePersona(c *gin.Context) {
	h.updatePersona(c, false)
}

// RebuildPersona rewrites the caller's profile now.
func (h *MemoryHandler) RebuildPersona(c *gin.Context) {
	h.rebuildPersona(c, false)
}

// DeletePersona forgets the caller's profile.
func (h *MemoryHandler) DeletePersona(c *gin.Context) {
	h.deletePersona(c, false)
}

// GetSharedPersona returns the team's operating doctrine.
func (h *MemoryHandler) GetSharedPersona(c *gin.Context) {
	if h.teamScopeOnly(c) {
		h.getPersona(c, true)
	}
}

// UpdateSharedPersona replaces the team's doctrine by hand.
func (h *MemoryHandler) UpdateSharedPersona(c *gin.Context) {
	if h.teamScopeOnly(c) {
		h.updatePersona(c, true)
	}
}

// RebuildSharedPersona rewrites the team's doctrine now.
func (h *MemoryHandler) RebuildSharedPersona(c *gin.Context) {
	if h.teamScopeOnly(c) {
		h.rebuildPersona(c, true)
	}
}

// DeleteSharedPersona forgets the team's doctrine.
func (h *MemoryHandler) DeleteSharedPersona(c *gin.Context) {
	if h.teamScopeOnly(c) {
		h.deletePersona(c, true)
	}
}

// teamScopeOnly refuses the agent scope: only the team has a doctrine.
func (h *MemoryHandler) teamScopeOnly(c *gin.Context) bool {
	if c.Param("scope") != types.MemoryScopeWorkspace {
		_ = c.Error(apperrors.NewBadRequestError("only the workspace scope has a doctrine"))
		return false
	}
	return true
}

func (h *MemoryHandler) getPersona(c *gin.Context, shared bool) {
	persona, err := h.memoryService.GetPersona(c.Request.Context(), shared)
	if err != nil {
		h.failScenes(c, err, "Failed to read the profile")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": persona})
}

func (h *MemoryHandler) updatePersona(c *gin.Context, shared bool) {
	var req types.MemoryPersonaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewBadRequestError("invalid request body"))
		return
	}
	if len([]rune(req.Content)) > types.MemoryPersonaEditMaxRunes {
		_ = c.Error(apperrors.NewValidationError("the profile is too long"))
		return
	}
	persona, err := h.memoryService.UpdatePersona(c.Request.Context(), shared, req.Content)
	if err != nil {
		h.failScenes(c, err, "Failed to save the profile")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": persona})
}

func (h *MemoryHandler) rebuildPersona(c *gin.Context, shared bool) {
	if err := h.memoryService.RebuildPersona(c.Request.Context(), shared); err != nil {
		h.failScenes(c, err, "Failed to rebuild the profile")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *MemoryHandler) deletePersona(c *gin.Context, shared bool) {
	if err := h.memoryService.DeletePersona(c.Request.Context(), shared); err != nil {
		h.failScenes(c, err, "Failed to delete the profile")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
