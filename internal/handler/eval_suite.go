package handler

import (
	stderrors "errors"
	"net/http"

	"github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// EvalSuiteHandler serves the workspace test sets and their runs.
type EvalSuiteHandler struct {
	svc *service.EvalSuiteService
}

// NewEvalSuiteHandler builds the handler.
func NewEvalSuiteHandler(svc *service.EvalSuiteService) *EvalSuiteHandler {
	return &EvalSuiteHandler{svc: svc}
}

func (h *EvalSuiteHandler) caller(c *gin.Context) (uint64, string, bool) {
	ctx := c.Request.Context()
	tenantID, ok := types.TenantIDFromContext(ctx)
	if !ok || tenantID == 0 {
		_ = c.Error(errors.NewUnauthorizedError("Unauthorized"))
		return 0, "", false
	}
	userID, _ := types.UserIDFromContext(ctx)
	return tenantID, userID, true
}

func (h *EvalSuiteHandler) fail(c *gin.Context, err error) {
	switch {
	case stderrors.Is(err, service.ErrEvalSetNotFound), stderrors.Is(err, service.ErrEvalRunNotFound):
		_ = c.Error(errors.NewNotFoundError(err.Error()))
	case stderrors.Is(err, service.ErrEvalRunBusy):
		_ = c.Error(errors.NewConflictError(err.Error()))
	case stderrors.Is(err, service.ErrEvalInvalid):
		_ = c.Error(errors.NewBadRequestError(err.Error()))
	default:
		logger.ErrorWithFields(c.Request.Context(), err, nil)
		_ = c.Error(errors.NewInternalServerError("Eval suite request failed"))
	}
}

// ListSets lists the workspace test sets.
func (h *EvalSuiteHandler) ListSets(c *gin.Context) {
	tenantID, _, ok := h.caller(c)
	if !ok {
		return
	}
	sets, err := h.svc.ListSets(c.Request.Context(), tenantID)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": sets})
}

// GetSet returns a test set with its questions.
func (h *EvalSuiteHandler) GetSet(c *gin.Context) {
	tenantID, _, ok := h.caller(c)
	if !ok {
		return
	}
	set, err := h.svc.GetSet(c.Request.Context(), tenantID, c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": set})
}

// CreateSet creates a test set.
func (h *EvalSuiteHandler) CreateSet(c *gin.Context) {
	tenantID, userID, ok := h.caller(c)
	if !ok {
		return
	}
	var in service.EvalSetInput
	if err := c.ShouldBindJSON(&in); err != nil {
		_ = c.Error(errors.NewBadRequestError("Invalid request data").WithDetails(err.Error()))
		return
	}
	set, err := h.svc.CreateSet(c.Request.Context(), tenantID, userID, &in)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": set})
}

// UpdateSet replaces a test set's name, agent and questions.
func (h *EvalSuiteHandler) UpdateSet(c *gin.Context) {
	tenantID, _, ok := h.caller(c)
	if !ok {
		return
	}
	var in service.EvalSetInput
	if err := c.ShouldBindJSON(&in); err != nil {
		_ = c.Error(errors.NewBadRequestError("Invalid request data").WithDetails(err.Error()))
		return
	}
	set, err := h.svc.UpdateSet(c.Request.Context(), tenantID, c.Param("id"), &in)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": set})
}

// DeleteSet deletes a test set and its runs.
func (h *EvalSuiteHandler) DeleteSet(c *gin.Context) {
	tenantID, _, ok := h.caller(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteSet(c.Request.Context(), tenantID, c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// StartRun runs a test set through its agent in the background.
func (h *EvalSuiteHandler) StartRun(c *gin.Context) {
	tenantID, userID, ok := h.caller(c)
	if !ok {
		return
	}
	var body struct {
		UseJudge bool `json:"use_judge"`
	}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			_ = c.Error(errors.NewBadRequestError("Invalid request data").WithDetails(err.Error()))
			return
		}
	}
	run, err := h.svc.StartRun(c.Request.Context(), tenantID, userID, c.Param("id"), body.UseJudge)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"success": true, "data": run})
}

// ListRuns lists the runs of a test set.
func (h *EvalSuiteHandler) ListRuns(c *gin.Context) {
	tenantID, _, ok := h.caller(c)
	if !ok {
		return
	}
	runs, err := h.svc.ListRuns(c.Request.Context(), tenantID, c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": runs})
}

// GetRun returns a run with its results.
func (h *EvalSuiteHandler) GetRun(c *gin.Context) {
	tenantID, _, ok := h.caller(c)
	if !ok {
		return
	}
	run, err := h.svc.GetRun(c.Request.Context(), tenantID, c.Param("run_id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": run})
}
