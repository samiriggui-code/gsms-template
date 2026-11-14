package types

import (
	_ "embed"
	"encoding/json"
	"sync"
)

// ui_theme_presets.json is written by frontend/scripts/export-theme-presets.mjs
// from frontend/src/theme/presets.ts (a front test checks they match). The
// server needs every colour of the built-in themes to dress the shipped site.
//
//go:embed ui_theme_presets.json
var uiThemePresetsJSON []byte

type uiThemePreset struct {
	ID    string            `json:"id"`
	Name  string            `json:"name"`
	Theme map[string]string `json:"theme"`
	Light map[string]string `json:"light"`
	Dark  map[string]string `json:"dark"`
}

var (
	uiThemePresetsOnce sync.Once
	uiThemePresets     map[string]*UIThemeCustom
)

func loadUIThemePresets() {
	uiThemePresets = map[string]*UIThemeCustom{}
	var rows []uiThemePreset
	if err := json.Unmarshal(uiThemePresetsJSON, &rows); err != nil {
		return
	}
	for _, p := range rows {
		uiThemePresets[p.ID] = &UIThemeCustom{Name: p.Name, Theme: p.Theme, Light: p.Light, Dark: p.Dark}
	}
}

// UIThemePresetVars returns every variable of a built-in theme, or nil.
func UIThemePresetVars(id string) *UIThemeCustom {
	uiThemePresetsOnce.Do(loadUIThemePresets)
	return uiThemePresets[id]
}

// ResolvedUITheme is the complete theme of a workspace: its imported theme, or
// the built-in one it chose, or the default theme.
func ResolvedUITheme(c *UIThemeConfig) *UIThemeCustom {
	if c != nil && c.PresetID == UIThemeCustomPresetID && c.Custom != nil && len(c.Custom.Light) > 0 {
		return c.Custom
	}
	if c != nil {
		if p := UIThemePresetVars(c.PresetID); p != nil {
			return p
		}
	}
	return UIThemePresetVars(UIThemeDefaultPresetID)
}
