package handler

import (
	"net/http"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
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
	var prevSite *types.UIThemeSite
	if tenant.UIThemeConfig != nil {
		prevSite = tenant.UIThemeConfig.Site
	}
	if cfg.Site == nil {
		cfg.Site = prevSite
	} else if !sameSitePages(prevSite, cfg.Site) && !types.IsSystemAdminFromContext(ctx) {
		_ = c.Error(errors.NewForbiddenError("Only a system administrator can apply a theme to the public site"))
		return
	}
	if !cfg.Site.Any() {
		cfg.Site = nil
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
	if cfg.Site.Any() {
		h.releaseSiteTheme(c, updated.ID, cfg.Site)
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": updated.EffectiveUITheme()})
}

func sameSitePages(a, b *types.UIThemeSite) bool {
	return a.Has(types.EmbedSitePlacementHomepage) == b.Has(types.EmbedSitePlacementHomepage) &&
		a.Has(types.EmbedSitePlacementDocs) == b.Has(types.EmbedSitePlacementDocs)
}

// releaseSiteTheme takes the pages dressed by workspace keep away from every
// other workspace: each page of the site shows a single theme. A failure is
// logged only, the public page then follows the first workspace found.
func (h *TenantHandler) releaseSiteTheme(c *gin.Context, keep uint64, taken *types.UIThemeSite) {
	ctx := c.Request.Context()
	tenants, err := h.service.ListAllTenants(ctx)
	if err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		return
	}
	for _, other := range tenants {
		if other == nil || other.ID == keep || other.UIThemeConfig == nil || !other.UIThemeConfig.Site.Any() {
			continue
		}
		site := *other.UIThemeConfig.Site
		changed := false
		if taken.Landing && site.Landing {
			site.Landing, changed = false, true
		}
		if taken.Docs && site.Docs {
			site.Docs, changed = false, true
		}
		if !changed {
			continue
		}
		cfg := *other.UIThemeConfig
		cfg.Site = nil
		if site.Any() {
			cfg.Site = &site
		}
		other.UIThemeConfig = &cfg
		if _, err := h.service.UpdateTenant(ctx, other); err != nil {
			logger.ErrorWithFields(ctx, err, map[string]interface{}{"tenant_id": other.ID})
		}
	}
}

// SiteTheme gives a page of the shipped site (homepage or docs) the theme of
// the workspace chosen for it in Settings → General, as tweakcn variables.
// Public and read-only: colours are not secret.
func SiteTheme(tenants interfaces.TenantService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Cache-Control", "public, max-age=60")
		ctx := c.Request.Context()
		placement := c.Param("placement")
		if !types.IsEmbedSitePlacement(placement) {
			c.JSON(http.StatusOK, gin.H{"enabled": false})
			return
		}
		rows, err := tenants.ListAllTenants(ctx)
		if err != nil {
			logger.ErrorWithFields(ctx, err, nil)
			c.JSON(http.StatusOK, gin.H{"enabled": false})
			return
		}
		for _, t := range rows {
			if t == nil || t.UIThemeConfig == nil || !t.UIThemeConfig.Site.Has(placement) {
				continue
			}
			theme := types.ResolvedUITheme(t.UIThemeConfig)
			if theme == nil {
				break
			}
			c.JSON(http.StatusOK, gin.H{
				"enabled": true,
				"name":    theme.Name,
				"theme":   theme.Theme,
				"light":   theme.Light,
				"dark":    theme.Dark,
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{"enabled": false})
	}
}
