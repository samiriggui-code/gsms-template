package service

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/types"
)

func TestArtifactBinderBindsResourceHandlesOnly(t *testing.T) {
	catalog := &fakeCatalog{}
	ref := types.BuildResourcePath("dHZ_fFslfs0GgJGaJZGjGA")
	NewArtifactBinder(catalog).BindArtifactsToMessage(context.Background(), "msg-1", types.MessageArtifacts{
		{URL: ref, FileName: "deck.pptx"},
		{URL: "local://raw/path.txt", FileName: "raw.txt"},
	})
	require.Equal(t, []bindCall{{
		ref: ref, ownerType: types.ResourceOwnerMessage, ownerID: "msg-1", relation: types.ResourceRelationArtifact,
	}}, catalog.binds)
}

func TestArtifactBinderToleratesMissingCatalogAndFailures(t *testing.T) {
	ref := types.BuildResourcePath("dHZ_fFslfs0GgJGaJZGjGA")
	artifacts := types.MessageArtifacts{{URL: ref}}
	NewArtifactBinder(nil).BindArtifactsToMessage(context.Background(), "msg-1", artifacts)
	var nilBinder *ArtifactBinder
	nilBinder.BindArtifactsToMessage(context.Background(), "msg-1", artifacts)

	failing := &fakeCatalog{bindErr: stderrors.New("db down")}
	NewArtifactBinder(failing).BindArtifactsToMessage(context.Background(), "msg-1", artifacts)
	require.Len(t, failing.binds, 1)

	empty := &fakeCatalog{}
	NewArtifactBinder(empty).BindArtifactsToMessage(context.Background(), "", artifacts)
	require.Empty(t, empty.binds)
}
