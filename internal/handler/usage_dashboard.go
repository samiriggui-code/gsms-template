package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// UsageDashboardHandler serves the workspace cost and usage dashboard.
type UsageDashboardHandler struct {
	svc *service.UsageDashboardService
}

// NewUsageDashboardHandler builds the handler.
func NewUsageDashboardHandler(svc *service.UsageDashboardService) *UsageDashboardHandler {
	return &UsageDashboardHandler{svc: svc}
}

// Get returns tokens, estimated costs and answer times of the last `days`
// days (30 by default), grouped by day, model, agent and channel. `tz` is
// the IANA time zone the days are cut in.
func (h *UsageDashboardHandler) Get(c *gin.Context) {
	ctx := c.Request.Context()
	tenant, _ := types.TenantInfoFromContext(ctx)
	if tenant == nil || tenant.ID == 0 {
		_ = c.Error(errors.NewUnauthorizedError("Unauthorized"))
		return
	}
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	loc := time.UTC
	if tz := c.Query("tz"); tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	dash, err := h.svc.Dashboard(ctx, tenant.ID, days, tenant.EffectiveCostConfig(), loc)
	if err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		_ = c.Error(errors.NewInternalServerError("Usage dashboard failed"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": dash})
}
