package handler

import (
	"net/http"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// GetTenantCostConfig returns the price list of the cost dashboard.
func (h *TenantHandler) GetTenantCostConfig(c *gin.Context) {
	tenant, _ := types.TenantInfoFromContext(c.Request.Context())
	if tenant == nil {
		_ = c.Error(errors.NewBadRequestError("Workspace is empty"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tenant.EffectiveCostConfig()})
}

// updateTenantCostConfigInternal saves the price list of the cost dashboard.
func (h *TenantHandler) updateTenantCostConfigInternal(c *gin.Context) {
	ctx := c.Request.Context()
	var cfg types.CostConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		_ = c.Error(errors.NewValidationError("Invalid request data").WithDetails(err.Error()))
		return
	}
	cfg.Normalize()
	if msg := cfg.Validate(); msg != "" {
		_ = c.Error(errors.NewBadRequestError(msg))
		return
	}
	tenant, _ := types.TenantInfoFromContext(ctx)
	if tenant == nil {
		_ = c.Error(errors.NewBadRequestError("Workspace is empty"))
		return
	}
	tenant.CostConfig = &cfg
	updated, err := h.service.UpdateTenant(ctx, tenant)
	if err != nil {
		if appErr, ok := errors.IsAppError(err); ok {
			_ = c.Error(appErr)
		} else {
			logger.ErrorWithFields(ctx, err, nil)
			_ = c.Error(errors.NewInternalServerError("Failed to update cost config").WithDetails(err.Error()))
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": updated.EffectiveCostConfig()})
}
