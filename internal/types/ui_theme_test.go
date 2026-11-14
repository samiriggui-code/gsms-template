package types

import (
	"strings"
	"testing"
)

func TestUIThemeConfigPreset(t *testing.T) {
	c := UIThemeConfig{PresetID: "  Nature ", Custom: &UIThemeCustom{Light: map[string]string{"primary": "red"}}}
	c.Normalize()
	if c.PresetID != "nature" || c.Custom != nil {
		t.Fatalf("normalize: got %+v", c)
	}
	if msg := c.Validate(); msg != "" {
		t.Fatalf("valid preset refused: %s", msg)
	}
	c = UIThemeConfig{PresetID: "inconnu"}
	if msg := c.Validate(); !strings.Contains(msg, "unknown preset_id") {
		t.Fatalf("unknown preset accepted: %q", msg)
	}
	if msg := (&UIThemeConfig{}).Validate(); msg == "" {
		t.Fatal("empty preset accepted")
	}
}

func TestUIThemeConfigCustom(t *testing.T) {
	ok := UIThemeConfig{PresetID: "custom", Custom: &UIThemeCustom{
		Name:  "Mon thème",
		Theme: map[string]string{"radius": "0.5rem", "font-sans": "Inter, sans-serif"},
		Light: map[string]string{"primary": " oklch(0.6171 0.1375 39.0427) ", "background": "#faf9f5"},
		Dark:  map[string]string{"primary": "hsl(15 63% 60%)"},
	}}
	ok.Normalize()
	if ok.Custom.Light["primary"] != "oklch(0.6171 0.1375 39.0427)" {
		t.Fatalf("values not trimmed: %q", ok.Custom.Light["primary"])
	}
	if msg := ok.Validate(); msg != "" {
		t.Fatalf("valid custom theme refused: %s", msg)
	}

	bad := []UIThemeConfig{
		{PresetID: "custom"},
		{PresetID: "custom", Custom: &UIThemeCustom{Light: map[string]string{}}},
		{PresetID: "custom", Custom: &UIThemeCustom{Light: map[string]string{"primary": "red; } body { display:none"}}},
		{PresetID: "custom", Custom: &UIThemeCustom{Light: map[string]string{"primary": "</style><script>"}}},
		{PresetID: "custom", Custom: &UIThemeCustom{Light: map[string]string{"--primary": "red"}}},
		{PresetID: "custom", Custom: &UIThemeCustom{Light: map[string]string{"primary": ""}}},
		{PresetID: "custom", Custom: &UIThemeCustom{Light: map[string]string{"primary": "red"}, Name: strings.Repeat("x", 61)}},
	}
	for i, c := range bad {
		c.Normalize()
		if msg := c.Validate(); msg == "" {
			t.Errorf("case %d accepted: %+v", i, c.Custom)
		}
	}
}

func TestEffectiveUIThemeNilWhenUnset(t *testing.T) {
	if (&Tenant{}).EffectiveUITheme() != nil {
		t.Fatal("unset theme should be nil")
	}
}

func TestUIThemeConfigCustomCSS(t *testing.T) {
	css := `:root {
  --background: oklch(0.9818 0.0054 95.0986);
  --primary: oklch(0.6171 0.1375 39.0427);
  --radius: 0.5rem;
  --font-sans: ui-sans-serif, system-ui, sans-serif;
  --shadow-sm: 0 1px 3px 0px hsl(0 0% 0% / 0.10);
}
.dark {
  --background: oklch(0.2679 0.0036 106.6427);
  --primary: oklch(0.6724 0.1308 38.7559);
  --radius: 1rem;
}
@theme inline { --color-primary: var(--primary); }`
	c := UIThemeConfig{CustomCSS: css, Custom: &UIThemeCustom{Name: "Collé"}}
	c.Normalize()
	if c.PresetID != "custom" || c.CustomCSS != "" || c.Custom == nil {
		t.Fatalf("css not converted: %+v", c)
	}
	if c.Custom.Name != "Collé" || c.Custom.Light["primary"] != "oklch(0.6171 0.1375 39.0427)" ||
		c.Custom.Dark["background"] != "oklch(0.2679 0.0036 106.6427)" || c.Custom.Theme["radius"] != "0.5rem" ||
		c.Custom.Theme["shadow-sm"] == "" || c.Custom.Light["radius"] != "" || c.Custom.Dark["radius"] != "" {
		t.Fatalf("bad split: %+v", c.Custom)
	}
	if _, ok := c.Custom.Light["color-primary"]; ok {
		t.Fatal("@theme inline must be ignored")
	}
	if msg := c.Validate(); msg != "" {
		t.Fatalf("pasted theme refused: %s", msg)
	}
}

func TestUIThemePrimaryColor(t *testing.T) {
	if got := UIThemePrimaryColor(nil); got != "#c96442" {
		t.Fatalf("default theme: got %q", got)
	}
	if got := UIThemePrimaryColor(&UIThemeConfig{PresetID: "gsknora"}); got != "#0051ff" {
		t.Fatalf("preset: got %q", got)
	}
	custom := &UIThemeConfig{PresetID: UIThemeCustomPresetID, Custom: &UIThemeCustom{
		Light: map[string]string{"primary": " #123456 "},
	}}
	if got := UIThemePrimaryColor(custom); got != "#123456" {
		t.Fatalf("custom: got %q", got)
	}
	if got := UIThemePrimaryColor(&UIThemeConfig{PresetID: "inconnu"}); got != "#c96442" {
		t.Fatalf("unknown preset falls back to the default: got %q", got)
	}
}
