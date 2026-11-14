package types

import (
	"encoding/json"
	"testing"
)

// Every built-in theme of the picker must be in the embedded file, with the
// primary colour already used for the chat launcher.
func TestUIThemePresetVarsMatchPicker(t *testing.T) {
	for _, id := range UIThemePresetIDs {
		p := UIThemePresetVars(id)
		if p == nil {
			t.Fatalf("theme %q missing from ui_theme_presets.json (run frontend/scripts/export-theme-presets.mjs)", id)
		}
		if p.Light["background"] == "" || p.Light["foreground"] == "" {
			t.Fatalf("theme %q has no light background/foreground", id)
		}
		if got, want := p.Light["primary"], uiThemePresetPrimary[id]; got != want {
			t.Fatalf("theme %q primary: file %q, uiThemePresetPrimary %q", id, got, want)
		}
	}
}

func TestResolvedUITheme(t *testing.T) {
	if got := ResolvedUITheme(nil); got == nil || got.Light["primary"] != uiThemePresetPrimary[UIThemeDefaultPresetID] {
		t.Fatalf("nil config should give the default theme, got %+v", got)
	}
	if got := ResolvedUITheme(&UIThemeConfig{PresetID: "nature"}); got.Name != "Nature" {
		t.Fatalf("preset not resolved: %+v", got)
	}
	custom := &UIThemeCustom{Name: "Moi", Light: map[string]string{"primary": "#123456"}}
	if got := ResolvedUITheme(&UIThemeConfig{PresetID: UIThemeCustomPresetID, Custom: custom}); got != custom {
		t.Fatalf("custom theme not resolved: %+v", got)
	}
}

func TestUIThemeSitePages(t *testing.T) {
	var none *UIThemeSite
	if none.Any() || none.Has(EmbedSitePlacementDocs) {
		t.Fatal("nil site should dress nothing")
	}
	s := &UIThemeSite{Docs: true}
	if !s.Any() || s.Has(EmbedSitePlacementHomepage) || !s.Has(EmbedSitePlacementDocs) || s.Has("autre") {
		t.Fatalf("pages: %+v", s)
	}
	var cfg UIThemeConfig
	if err := json.Unmarshal([]byte(`{"preset_id":"claude","site":{"landing":true,"docs":false}}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if !cfg.Site.Landing || cfg.Site.Docs {
		t.Fatalf("site not decoded: %+v", cfg.Site)
	}
}
