package handler

import (
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

func TestValidateUIThemeBrand(t *testing.T) {
	png := "data:image/png;base64,iVBORw0KGgo="
	if msg := validateUIThemeBrand(&types.UIThemeBrand{Logo: png, Icon: png}); msg != "" {
		t.Fatalf("small PNG refused: %s", msg)
	}
	if msg := validateUIThemeBrand(&types.UIThemeBrand{}); msg != "" {
		t.Fatalf("empty brand refused: %s", msg)
	}
	svg := "data:image/svg+xml;base64,PHN2Zz48L3N2Zz4="
	if msg := validateUIThemeBrand(&types.UIThemeBrand{Logo: svg}); msg == "" {
		t.Fatal("SVG logo accepted")
	}
	if msg := validateUIThemeBrand(&types.UIThemeBrand{Icon: "https://example.com/i.png"}); msg == "" {
		t.Fatal("external icon URL accepted")
	}
	big := "data:image/png;base64," + strings.Repeat("AAAA", (70<<10)/3)
	if msg := validateUIThemeBrand(&types.UIThemeBrand{Icon: big}); msg == "" {
		t.Fatal("icon over 64 KB accepted")
	}
}
