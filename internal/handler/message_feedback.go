package handler

import (
	stderrors "errors"
	"net/http"
	"strconv"

	"github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	secutils "github.com/Tencent/WeKnora/internal/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// MessageFeedbackHandler serves thumbs up and down on answers, and their
// review by workspace admins.
type MessageFeedbackHandler struct {
	svc *service.MessageFeedbackService
}

// NewMessageFeedbackHandler builds the handler.
func NewMessageFeedbackHandler(svc *service.MessageFeedbackService) *MessageFeedbackHandler {
	return &MessageFeedbackHandler{svc: svc}
}

func (h *MessageFeedbackHandler) fail(c *gin.Context, err error) {
	var appErr *errors.AppError
	switch {
	case stderrors.As(err, &appErr):
		_ = c.Error(appErr)
	case stderrors.Is(err, service.ErrFeedbackNotFound), stderrors.Is(err, service.ErrEvalSetNotFound):
		_ = c.Error(errors.NewNotFoundError(err.Error()))
	case stderrors.Is(err, gorm.ErrRecordNotFound), stderrors.Is(err, errors.ErrSessionNotFound):
		_ = c.Error(errors.NewNotFoundError("message not found"))
	case stderrors.Is(err, service.ErrFeedbackInvalid):
		_ = c.Error(errors.NewBadRequestError(err.Error()))
	default:
		logger.ErrorWithFields(c.Request.Context(), err, nil)
		_ = c.Error(errors.NewInternalServerError("Feedback request failed"))
	}
}

func (h *MessageFeedbackHandler) tenant(c *gin.Context) (uint64, bool) {
	tenantID, ok := types.TenantIDFromContext(c.Request.Context())
	if !ok || tenantID == 0 {
		_ = c.Error(errors.NewUnauthorizedError("Unauthorized"))
		return 0, false
	}
	return tenantID, true
}

// Rate records the caller's thumbs up or down on an answer.
func (h *MessageFeedbackHandler) Rate(c *gin.Context) {
	var in service.FeedbackInput
	if err := c.ShouldBindJSON(&in); err != nil {
		_ = c.Error(errors.NewBadRequestError("Invalid request data").WithDetails(err.Error()))
		return
	}
	fb, err := h.svc.Rate(c.Request.Context(), secutils.SanitizeForLog(c.Param("id")),
		secutils.SanitizeForLog(c.Param("message_id")), &in)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": fb})
}

// Remove deletes the caller's rating of an answer.
func (h *MessageFeedbackHandler) Remove(c *gin.Context) {
	if err := h.svc.Remove(c.Request.Context(), secutils.SanitizeForLog(c.Param("id")),
		secutils.SanitizeForLog(c.Param("message_id"))); err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// MineInSession lists the caller's ratings in a conversation.
func (h *MessageFeedbackHandler) MineInSession(c *gin.Context) {
	items, err := h.svc.MineInSession(c.Request.Context(), secutils.SanitizeForLog(c.Param("id")))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

// List returns the workspace's feedback for review.
func (h *MessageFeedbackHandler) List(c *gin.Context) {
	tenantID, ok := h.tenant(c)
	if !ok {
		return
	}
	rating, _ := strconv.Atoi(c.Query("rating"))
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("page_size"))
	result, err := h.svc.List(c.Request.Context(), tenantID, service.FeedbackFilter{
		Rating: rating, Status: c.Query("status"), AgentID: c.Query("agent_id"), Page: page, PageSize: size,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": result})
}

func (h *MessageFeedbackHandler) promotion(c *gin.Context) (*service.FeedbackPromotion, bool) {
	var p service.FeedbackPromotion
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&p); err != nil {
			_ = c.Error(errors.NewBadRequestError("Invalid request data").WithDetails(err.Error()))
			return nil, false
		}
	}
	return &p, true
}

// AddToEval turns a feedback into a question of a test set.
func (h *MessageFeedbackHandler) AddToEval(c *gin.Context) {
	tenantID, ok := h.tenant(c)
	if !ok {
		return
	}
	p, ok := h.promotion(c)
	if !ok {
		return
	}
	fb, err := h.svc.AddToEval(c.Request.Context(), tenantID, c.Param("id"), p)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": fb})
}

// AddToFAQ turns a feedback into a FAQ entry.
func (h *MessageFeedbackHandler) AddToFAQ(c *gin.Context) {
	tenantID, ok := h.tenant(c)
	if !ok {
		return
	}
	p, ok := h.promotion(c)
	if !ok {
		return
	}
	fb, err := h.svc.AddToFAQ(c.Request.Context(), tenantID, c.Param("id"), p)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": fb})
}

// SetStatus dismisses a feedback or puts it back to review.
func (h *MessageFeedbackHandler) SetStatus(c *gin.Context) {
	tenantID, ok := h.tenant(c)
	if !ok {
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		_ = c.Error(errors.NewBadRequestError("Invalid request data").WithDetails(err.Error()))
		return
	}
	fb, err := h.svc.SetStatus(c.Request.Context(), tenantID, c.Param("id"), body.Status)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": fb})
}
