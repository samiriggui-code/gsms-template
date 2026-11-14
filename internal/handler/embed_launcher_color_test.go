package handler

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

func TestLauncherColorFollowsTheWorkspaceTheme(t *testing.T) {
	h := &EmbedChannelHandler{}
	ctx := t.Context()
	if got := h.launcherColor(ctx, &types.EmbedChannel{PrimaryColor: "#123456"}); got != "#123456" {
		t.Fatalf("own colour: got %q", got)
	}
	if got := h.launcherColor(ctx, &types.EmbedChannel{}); got != "#c96442" {
		t.Fatalf("empty colour follows the default theme: got %q", got)
	}
}
