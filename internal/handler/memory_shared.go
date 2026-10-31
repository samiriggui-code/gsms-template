package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/application/service/memory"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
)

// Shared memory manager: workspace admins review the notes shared by the whole
// team (scope "workspace") or by everyone talking to one agent (scope "agent",
// agent id in ?ref=). The service confines every call to the caller's tenant,
// so a ref can never reach another workspace.

func sharedRef(c *gin.Context) types.SharedMemoryScopeRef {
	return types.SharedMemoryScopeRef{Scope: c.Param("scope"), Ref: c.Query("ref")}
}

func (h *MemoryHandler) failShared(c *gin.Context, err error, message string) {
	switch {
	case errors.Is(err, memory.ErrInvalidSharedScope):
		_ = c.Error(apperrors.NewBadRequestError("unknown shared scope or missing ref"))
	case errors.Is(err, memory.ErrSharedScopeDisabled):
		_ = c.Error(apperrors.NewBadRequestError("this shared memory scope is disabled for the workspace"))
	default:
		h.fail(c, err, message)
	}
}

// ListSharedItems lists the notes of one shared scope.
func (h *MemoryHandler) ListSharedItems(c *gin.Context) {
	status := c.Query("status")
	switch status {
	case "", types.MemoryStatusActive, types.MemoryStatusSuperseded,
		types.MemoryStatusArchived, types.MemoryStatusPending:
	default:
		_ = c.Error(apperrors.NewBadRequestError("unsupported status"))
		return
	}
	limit, offset := memoryListPaging(c)
	items, total, err := h.memoryService.ListSharedItems(c.Request.Context(), sharedRef(c), status, limit, offset)
	if err != nil {
		h.failShared(c, err, "Failed to list shared memories")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items, "total": total})
}

// CreateSharedItem adds a note written by an admin; it takes effect at once.
func (h *MemoryHandler) CreateSharedItem(c *gin.Context) {
	var req createMemoryItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewValidationError("Invalid request data").WithDetails(err.Error()))
		return
	}
	item, err := h.memoryService.CreateSharedItem(
		c.Request.Context(), sharedRef(c), req.Kind, req.Content, req.Importance)
	if err != nil {
		h.failShared(c, err, "Failed to create shared memory")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// UpdateSharedItem edits one shared note.
func (h *MemoryHandler) UpdateSharedItem(c *gin.Context) {
	var req updateMemoryItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewValidationError("Invalid request data").WithDetails(err.Error()))
		return
	}
	item, err := h.memoryService.UpdateSharedItem(
		c.Request.Context(), sharedRef(c), c.Param("id"), req.Content, req.Importance)
	if err != nil {
		h.failShared(c, err, "Failed to update shared memory")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// DeleteSharedItem forgets one shared note.
func (h *MemoryHandler) DeleteSharedItem(c *gin.Context) {
	if err := h.memoryService.DeleteSharedItem(c.Request.Context(), sharedRef(c), c.Param("id")); err != nil {
		h.failShared(c, err, "Failed to delete shared memory")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// ConfirmSharedItem approves a pending shared note.
func (h *MemoryHandler) ConfirmSharedItem(c *gin.Context) {
	item, err := h.memoryService.ConfirmSharedItem(c.Request.Context(), sharedRef(c), c.Param("id"))
	if err != nil {
		h.failShared(c, err, "Failed to confirm shared memory")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// RejectSharedItem declines a pending shared note.
func (h *MemoryHandler) RejectSharedItem(c *gin.Context) {
	if err := h.memoryService.RejectSharedItem(c.Request.Context(), sharedRef(c), c.Param("id")); err != nil {
		h.failShared(c, err, "Failed to reject shared memory")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
