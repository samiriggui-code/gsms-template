package handler

import (
	"net/http"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// GetTenantUITheme returns the colour theme of the workspace in context, or
// null when the admin has not chosen one. Every member may read it.
func (h *TenantHandler) GetTenantUITheme(c *gin.Context) {
	tenant, _ := types.TenantInfoFromContext(c.Request.Context())
	h.respondUITheme(c, tenant)
}

// updateTenantUIThemeInternal saves the colour theme of the workspace in
// context (admins only, enforced by the route).
func (h *TenantHandler) updateTenantUIThemeInternal(c *gin.Context) {
	tenant, _ := types.TenantInfoFromContext(c.Request.Context())
	h.saveUITheme(c, tenant)
}

// callerWorkspace loads the authenticated caller's own workspace, never the
// one named by a header or a path, for the /tenants/current/* routes.
func (h *TenantHandler) callerWorkspace(c *gin.Context) *types.Tenant {
	ctx := c.Request.Context()
	id := types.CallerFromContext(ctx).TenantID
	if id == 0 {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "workspace context missing"})
		return nil
	}
	tenant, err := h.service.GetTenantByID(ctx, id)
	if err != nil || tenant == nil {
		_ = c.Error(errors.NewNotFoundError("Workspace not found"))
		return nil
	}
	return tenant
}

func (h *TenantHandler) respondUITheme(c *gin.Context, tenant *types.Tenant) {
	if tenant == nil {
		_ = c.Error(errors.NewBadRequestError("Workspace is empty"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tenant.EffectiveUITheme()})
}

func (h *TenantHandler) saveUITheme(c *gin.Context, tenant *types.Tenant) {
	ctx := c.Request.Context()
	var cfg types.UIThemeConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		_ = c.Error(errors.NewValidationError("Invalid request data").WithDetails(err.Error()))
		return
	}
	cfg.Normalize()
	if msg := cfg.Validate(); msg != "" {
		_ = c.Error(errors.NewBadRequestError(msg))
		return
	}
	if tenant == nil {
		_ = c.Error(errors.NewBadRequestError("Workspace is empty"))
		return
	}
	tenant.UIThemeConfig = &cfg
	updated, err := h.service.UpdateTenant(ctx, tenant)
	if err != nil {
		if appErr, ok := errors.IsAppError(err); ok {
			_ = c.Error(appErr)
		} else {
			logger.ErrorWithFields(ctx, err, nil)
			_ = c.Error(errors.NewInternalServerError("Failed to update the theme").WithDetails(err.Error()))
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": updated.EffectiveUITheme()})
}
