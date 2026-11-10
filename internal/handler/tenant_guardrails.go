package handler

import (
	"net/http"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// GetTenantGuardrailsConfig returns the workspace guardrails setting, or the
// default one when the workspace never saved it.
func (h *TenantHandler) GetTenantGuardrailsConfig(c *gin.Context) {
	ctx := c.Request.Context()
	tenant, _ := types.TenantInfoFromContext(ctx)
	if tenant == nil {
		logger.Error(ctx, "Workspace is empty")
		_ = c.Error(errors.NewBadRequestError("Workspace is empty"))
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    tenant.EffectiveGuardrails(),
	})
}

// updateTenantGuardrailsConfigInternal saves the workspace guardrails setting.
func (h *TenantHandler) updateTenantGuardrailsConfigInternal(c *gin.Context) {
	ctx := c.Request.Context()

	var cfg types.GuardrailsConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		logger.Error(ctx, "Failed to parse request parameters", err)
		_ = c.Error(errors.NewValidationError("Invalid request data").WithDetails(err.Error()))
		return
	}
	if cfg.Mode != "" && !cfg.Mode.Valid() {
		_ = c.Error(errors.NewBadRequestError("mode must be off, log or block"))
		return
	}
	cfg.Normalize()
	if msg := cfg.Validate(); msg != "" {
		_ = c.Error(errors.NewBadRequestError(msg))
		return
	}

	tenant, _ := types.TenantInfoFromContext(ctx)
	if tenant == nil {
		logger.Error(ctx, "Workspace is empty")
		_ = c.Error(errors.NewBadRequestError("Workspace is empty"))
		return
	}

	tenant.GuardrailsConfig = &cfg
	updatedTenant, err := h.service.UpdateTenant(ctx, tenant)
	if err != nil {
		if appErr, ok := errors.IsAppError(err); ok {
			_ = c.Error(appErr)
		} else {
			logger.ErrorWithFields(ctx, err, nil)
			_ = c.Error(errors.NewInternalServerError("Failed to update guardrails config").WithDetails(err.Error()))
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    updatedTenant.EffectiveGuardrails(),
		"message": "Guardrails configuration updated successfully",
	})
}
