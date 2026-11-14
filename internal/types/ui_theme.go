package types

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// UIThemeConfig is the colour theme of a workspace, chosen by its admin in
// Settings → General and applied to every member and to the embedded chat.
// PresetID names a built-in theme of the front end (frontend/src/theme/presets.ts);
// "custom" means Custom holds a theme imported from tweakcn.
type UIThemeConfig struct {
	PresetID string         `json:"preset_id"`
	Custom   *UIThemeCustom `json:"custom,omitempty"`
	// CustomCSS is input only: a theme pasted as CSS (tweakcn "Code" export,
	// :root { … } and .dark { … }). Normalize turns it into Custom.
	CustomCSS string `json:"custom_css,omitempty"`
	// Site says whether the shipped site (homepage, documentation) also takes
	// this theme. A single workspace dresses each page of the site. In a
	// request, nil keeps the current choice.
	Site *UIThemeSite `json:"site,omitempty"`
	// Brand is the workspace's own logo and icon, shown in place of the
	// GsKnora ones. In a request, nil keeps the current images.
	Brand *UIThemeBrand `json:"brand,omitempty"`
}

// UIThemeBrand holds images uploaded by the workspace admin, resized in the
// browser and sent as data URLs (PNG, JPEG or WebP; SVG is refused because it
// can carry script). An empty field means the GsKnora default.
type UIThemeBrand struct {
	// Logo replaces the GsKnora logo (menu, sign-in page).
	Logo string `json:"logo,omitempty"`
	// Icon replaces the browser tab icon and the small square logo.
	Icon string `json:"icon,omitempty"`
}

// Empty reports whether no image is set.
func (b *UIThemeBrand) Empty() bool { return b == nil || (b.Logo == "" && b.Icon == "") }

// UIThemeSite lists the pages of the shipped site dressed with the theme.
type UIThemeSite struct {
	Landing bool `json:"landing"`
	Docs    bool `json:"docs"`
}

// Any reports whether at least one page of the site takes the theme.
func (s *UIThemeSite) Any() bool { return s != nil && (s.Landing || s.Docs) }

// Has reports whether the page (homepage or docs) takes the theme.
func (s *UIThemeSite) Has(placement string) bool {
	if s == nil {
		return false
	}
	switch placement {
	case EmbedSitePlacementHomepage:
		return s.Landing
	case EmbedSitePlacementDocs:
		return s.Docs
	}
	return false
}

// UIThemeCustom is an imported theme, in the tweakcn / shadcn format:
// CSS variable names without the leading "--", one set per mode.
type UIThemeCustom struct {
	Name  string            `json:"name"`
	Theme map[string]string `json:"theme"`
	Light map[string]string `json:"light"`
	Dark  map[string]string `json:"dark"`
}

// UIThemeCustomPresetID marks a workspace theme stored in Custom.
const UIThemeCustomPresetID = "custom"

// UIThemePresetIDs lists the built-in themes, in the order of the picker.
// Keep in sync with frontend/src/theme/presets.ts (checked by a front test).
var UIThemePresetIDs = []string{
	"claude",
	"gsknora",
	"modern-minimal",
	"vercel",
	"ocean-breeze",
	"nature",
	"amethyst-haze",
	"caffeine",
}

// UIThemeDefaultPresetID is the theme of a workspace that never chose one.
// Keep in sync with DEFAULT_COLOR_THEME_ID in frontend/src/theme/presets.ts.
const UIThemeDefaultPresetID = "claude"

// uiThemePresetPrimary is the light-mode primary colour of each built-in theme,
// copied from frontend/src/theme/presets.ts. It colours what is drawn outside
// the app, such as the chat launcher on a client's site.
var uiThemePresetPrimary = map[string]string{
	"claude":         "#c96442",
	"gsknora":        "#0051ff",
	"modern-minimal": "oklch(0.6231 0.1880 259.8145)",
	"vercel":         "oklch(0 0 0)",
	"ocean-breeze":   "oklch(0.7227 0.1920 149.5793)",
	"nature":         "oklch(0.5234 0.1347 144.1672)",
	"amethyst-haze":  "oklch(0.6104 0.0767 299.7335)",
	"caffeine":       "oklch(0.4341 0.0392 41.9938)",
}

// UIThemePrimaryColor is the light-mode primary colour of a workspace theme;
// nil means the default theme.
func UIThemePrimaryColor(c *UIThemeConfig) string {
	if c != nil && c.PresetID == UIThemeCustomPresetID && c.Custom != nil {
		if v := strings.TrimSpace(c.Custom.Light["primary"]); v != "" {
			return v
		}
	}
	if c != nil {
		if v, ok := uiThemePresetPrimary[c.PresetID]; ok {
			return v
		}
	}
	return uiThemePresetPrimary[UIThemeDefaultPresetID]
}

// IsUIThemePreset reports whether id names a built-in theme.
func IsUIThemePreset(id string) bool {
	for _, p := range UIThemePresetIDs {
		if p == id {
			return true
		}
	}
	return false
}

const (
	maxUIThemeVars     = 80
	maxUIThemeValueLen = 400
	maxUIThemeNameLen  = 60
)

var (
	uiThemePresetIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	uiThemeVarNamePattern  = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
)

// Normalize trims the names and values.
func (c *UIThemeConfig) Normalize() {
	c.PresetID = strings.ToLower(strings.TrimSpace(c.PresetID))
	if css := strings.TrimSpace(c.CustomCSS); css != "" {
		if c.PresetID == "" {
			c.PresetID = UIThemeCustomPresetID
		}
		if c.PresetID == UIThemeCustomPresetID {
			name := ""
			if c.Custom != nil {
				name = c.Custom.Name
			}
			c.Custom = ParseThemeCSS(css)
			c.Custom.Name = name
		}
	}
	c.CustomCSS = ""
	if c.PresetID != UIThemeCustomPresetID {
		c.Custom = nil
		return
	}
	if c.Custom == nil {
		return
	}
	c.Custom.Name = strings.TrimSpace(c.Custom.Name)
	for _, vars := range []map[string]string{c.Custom.Theme, c.Custom.Light, c.Custom.Dark} {
		for k, v := range vars {
			vars[k] = strings.TrimSpace(v)
		}
	}
}

// Validate returns a message when the theme cannot be stored. Values end up in
// a <style> element of the page, so characters that could close a declaration
// or a rule, or open markup, are refused.
func (c *UIThemeConfig) Validate() string {
	if c.PresetID == "" {
		return "preset_id is required"
	}
	if !uiThemePresetIDPattern.MatchString(c.PresetID) {
		return "invalid preset_id"
	}
	if c.PresetID != UIThemeCustomPresetID {
		if !IsUIThemePreset(c.PresetID) {
			return "unknown preset_id; use one of: " + strings.Join(UIThemePresetIDs, ", ") + " or custom"
		}
		return ""
	}
	if c.Custom == nil || len(c.Custom.Light) == 0 {
		return "a custom theme needs its light colours"
	}
	if len([]rune(c.Custom.Name)) > maxUIThemeNameLen {
		return "theme name is too long"
	}
	total := len(c.Custom.Theme) + len(c.Custom.Light) + len(c.Custom.Dark)
	if total > 3*maxUIThemeVars {
		return "too many theme variables"
	}
	for _, vars := range []map[string]string{c.Custom.Theme, c.Custom.Light, c.Custom.Dark} {
		if len(vars) > maxUIThemeVars {
			return "too many theme variables"
		}
		for k, v := range vars {
			if !uiThemeVarNamePattern.MatchString(k) {
				return "invalid theme variable name"
			}
			if v == "" || len(v) > maxUIThemeValueLen || strings.ContainsAny(v, ";{}<>\\") {
				return "invalid theme value for " + k
			}
		}
	}
	return ""
}

// EffectiveUITheme is the workspace theme, or nil when none was chosen
// (the front end then uses its default theme).
func (t *Tenant) EffectiveUITheme() *UIThemeConfig {
	if t == nil || t.UIThemeConfig == nil || t.UIThemeConfig.PresetID == "" {
		return nil
	}
	cfg := *t.UIThemeConfig
	return &cfg
}

// Value implements driver.Valuer for JSON storage.
func (c UIThemeConfig) Value() (driver.Value, error) { return json.Marshal(c) }

// Scan implements sql.Scanner for JSON storage.
func (c *UIThemeConfig) Scan(value interface{}) error {
	var b []byte
	switch v := value.(type) {
	case nil:
		return nil
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return errors.New("unsupported type for UIThemeConfig")
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, c)
}

// themeSharedVars are the tweakcn variables that do not change with the mode.
var themeSharedVars = map[string]bool{
	"radius": true, "font-sans": true, "font-serif": true, "font-mono": true,
	"letter-spacing": true, "spacing": true, "tracking-normal": true,
}

var (
	themeBlockPattern = regexp.MustCompile(`(?s)(:root|\.dark)\s*\{([^{}]*)\}`)
	themeDeclPattern  = regexp.MustCompile(`--([a-zA-Z0-9-]+)\s*:\s*([^;]+);?`)
)

// ParseThemeCSS reads a theme pasted as CSS: the declarations of :root go to
// Light, those of .dark to Dark, and radius, fonts and shadows to Theme.
// Other rules (@theme inline, body…) are ignored. Validate checks the result.
func ParseThemeCSS(css string) *UIThemeCustom {
	out := &UIThemeCustom{Theme: map[string]string{}, Light: map[string]string{}, Dark: map[string]string{}}
	for _, block := range themeBlockPattern.FindAllStringSubmatch(css, -1) {
		dark := block[1] == ".dark"
		for _, decl := range themeDeclPattern.FindAllStringSubmatch(block[2], -1) {
			name := strings.ToLower(decl[1])
			value := strings.TrimSpace(decl[2])
			switch {
			case themeSharedVars[name] || strings.HasPrefix(name, "shadow"):
				if !dark {
					out.Theme[name] = value
				}
			case dark:
				out.Dark[name] = value
			default:
				out.Light[name] = value
			}
		}
	}
	return out
}
