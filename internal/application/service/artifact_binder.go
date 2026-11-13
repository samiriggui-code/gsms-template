package service

import (
	"context"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// ArtifactBinder makes a message an owner of the stored files attached to it
// (for example the files a delegated agent produced), so they are tracked as
// resources of that message and not only through the messages.artifacts JSON.
type ArtifactBinder struct {
	catalog interfaces.ResourceCatalog
}

// NewArtifactBinder returns a binder. A nil catalog (resource registry
// disabled) yields a binder that does nothing; the files stay downloadable.
func NewArtifactBinder(catalog interfaces.ResourceCatalog) *ArtifactBinder {
	return &ArtifactBinder{catalog: catalog}
}

// BindArtifactsToMessage binds each artifact's resource handle to messageID.
// Best-effort: a binding failure never discards the artifact. Raw provider
// paths (no resource:// handle) are left unbound.
func (b *ArtifactBinder) BindArtifactsToMessage(
	ctx context.Context, messageID string, artifacts types.MessageArtifacts,
) {
	if b == nil || b.catalog == nil || messageID == "" {
		return
	}
	for _, artifact := range artifacts {
		if _, ok := types.ParseResourcePath(artifact.URL); !ok {
			continue
		}
		if err := b.catalog.Bind(ctx, artifact.URL, types.ResourceOwnerMessage, messageID,
			types.ResourceRelationArtifact); err != nil {
			logger.Warnf(ctx, "[ArtifactBinder] bind artifact resource failed: message=%s ref=%s err=%v",
				messageID, artifact.URL, err)
		}
	}
}
