package handler

import (
	"github.com/gin-gonic/gin"
)

// WorkspaceThemeCustom is a colour theme imported from tweakcn / shadcn:
// CSS variable names without the leading "--" (background, foreground, primary,
// primary-foreground, card, muted, border, ring, sidebar, radius, font-sans…).
type WorkspaceThemeCustom struct {
	// Display name of the imported theme.
	Name string `json:"name"`
	// Variables shared by both modes (radius, font-sans, font-mono, shadow-*).
	Theme map[string]string `json:"theme"`
	// Light mode colours; required.
	Light map[string]string `json:"light"`
	// Dark mode colours; optional.
	Dark map[string]string `json:"dark"`
}

// WorkspaceThemeRequest selects the colour theme of the workspace.
type WorkspaceThemeRequest struct {
	// Built-in theme: claude, gsknora, modern-minimal, vercel, ocean-breeze, nature, amethyst-haze, caffeine; or "custom" with custom set.
	PresetID string `json:"preset_id" binding:"required" extensions:"x-agent"`
	// Imported theme as variables, only when preset_id is "custom" (used by the settings page).
	Custom *WorkspaceThemeCustom `json:"custom,omitempty"`
	// Imported theme pasted as CSS (tweakcn "Code" tab: :root { … } and .dark { … }); sets preset_id to custom.
	CustomCSS string `json:"custom_css,omitempty" extensions:"x-agent,x-agent-max-bytes=20000"`
	// Display name of a pasted theme.
	CustomName string `json:"custom_name,omitempty" extensions:"x-agent"`
}

// WorkspaceThemeCustomView is what the Assistant sees of an imported theme.
type WorkspaceThemeCustomView struct {
	// Display name of the imported theme.
	Name string `json:"name" extensions:"x-agent"`
}

// WorkspaceThemeView is the stored theme as the Assistant sees it.
type WorkspaceThemeView struct {
	// Built-in theme id, or "custom" for an imported theme.
	PresetID string `json:"preset_id" extensions:"x-agent"`
	// Imported theme, when preset_id is "custom".
	Custom *WorkspaceThemeCustomView `json:"custom,omitempty" extensions:"x-agent"`
}

// WorkspaceThemeResponse is the stored theme; data is null when the default theme applies.
type WorkspaceThemeResponse struct {
	Success bool                `json:"success"`
	Data    *WorkspaceThemeView `json:"data"`
}

// GetCurrentWorkspaceTheme godoc
// @Summary 查询当前空间的界面主题
// @Tags 空间管理
// @Produce json
// @Success 200 {object} WorkspaceThemeResponse
// @Security Bearer
// @x-agent {"id":"workspace_theme.get","risk":"read"}
// @x-agent-hint "Reads the colour theme of the current workspace, seen by every member and by the embedded chat. data null means the default theme (claude). Built-in themes: claude, gsknora, modern-minimal, vercel, ocean-breeze, nature, amethyst-haze, caffeine. Light/dark mode is a personal choice and is not part of it."
// @Router /tenants/current/ui-theme [get]
func (h *TenantHandler) GetCurrentWorkspaceTheme(c *gin.Context) {
	if tenant := h.callerWorkspace(c); tenant != nil {
		h.respondUITheme(c, tenant)
	}
}

// UpdateCurrentWorkspaceTheme godoc
// @Summary 修改当前空间的界面主题
// @Tags 空间管理
// @Accept json
// @Produce json
// @Param request body WorkspaceThemeRequest true "主题"
// @Success 200 {object} WorkspaceThemeResponse
// @Security Bearer
// @x-agent {"id":"workspace_theme.update","risk":"write","role":"admin","target":"workspace_theme.get","label":"preset_id"}
// @x-agent-hint "Applies a colour theme to the whole current workspace (every member and the embedded chat) at once. Use a built-in preset_id (claude, gsknora, modern-minimal, vercel, ocean-breeze, nature, amethyst-haze, caffeine). For a theme pasted from tweakcn, set custom_css to the pasted CSS unchanged (its :root and .dark blocks; preset_id may be omitted or custom) and custom_name to a short name. Values cannot contain ; { } < > or backslash. Does not change the personal light/dark choice."
// @Router /tenants/current/ui-theme [put]
func (h *TenantHandler) UpdateCurrentWorkspaceTheme(c *gin.Context) {
	if tenant := h.callerWorkspace(c); tenant != nil {
		h.saveUITheme(c, tenant)
	}
}
