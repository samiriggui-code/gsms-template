package memory

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

// sharedCfg turns memory on with personal memory explicit-only and the given
// shared scope policies.
func sharedCfg(scopes map[string]types.MemoryScopePolicy) *types.MemoryConfig {
	return &types.MemoryConfig{Enabled: true, WriteMode: types.MemoryWriteExplicitOnly, Scopes: scopes}
}

func userCtx(t *testing.T, tenantID uint64, userID string) context.Context {
	t.Helper()
	ctx := context.WithValue(t.Context(), types.TenantIDContextKey, tenantID)
	return types.WithPrincipal(ctx, types.Principal{Type: types.PrincipalWebUser, ID: userID})
}

var team = types.SharedMemoryScopeRef{Scope: types.MemoryScopeWorkspace}

func TestScopePoliciesNormalize(t *testing.T) {
	cfg := &types.MemoryConfig{Scopes: map[string]types.MemoryScopePolicy{
		types.MemoryScopeWorkspace: {Mode: "auto", MaxItems: 999999},
		"project":                  {Mode: "auto"},
	}}
	cfg.Normalize()
	require.NotContains(t, cfg.Scopes, "project", "unknown scopes are dropped")
	require.Equal(t, types.MemoryScopeModeAuto, cfg.Scopes[types.MemoryScopeWorkspace].Mode)
	require.Equal(t, types.MaxSharedMemoryMaxItems, cfg.Scopes[types.MemoryScopeWorkspace].MaxItems)
	require.Equal(t, types.MemoryScopeModeOff, cfg.Scopes[types.MemoryScopeAgent].Mode, "missing scopes are off")

	require.False(t, (&types.MemoryConfig{}).SharedScopeEnabled(types.MemoryScopeWorkspace),
		"existing workspaces keep personal memory only")
}

func TestTeamNotesAreRecalledForEveryMember(t *testing.T) {
	svc, _, tenantRepo := newMemoryHarness(t)
	tenantRepo.set(1, sharedCfg(map[string]types.MemoryScopePolicy{
		types.MemoryScopeWorkspace: {Mode: types.MemoryScopeModeExplicit},
	}))

	_, err := svc.CreateSharedItem(userCtx(t, 1, "admin"), team, types.MemoryKindFact,
		"Le client Acme exige une validation juridique avant chaque livraison", 4)
	require.NoError(t, err)

	recall := svc.Recall(userCtx(t, 1, "bob"), "Comment livrer le projet Acme ?")
	require.Contains(t, recall.Prompt, `<shared_memory scope="workspace">`)
	require.Contains(t, recall.Prompt, "validation juridique")
	used := types.UsedMemoriesFromItems(recall.Items)
	require.Len(t, used, 1)
	require.Equal(t, types.MemoryScopeWorkspace, used[0].Scope, "the chat UI can tell shared notes apart")

	// Another workspace never sees them.
	tenantRepo.set(2, sharedCfg(map[string]types.MemoryScopePolicy{
		types.MemoryScopeWorkspace: {Mode: types.MemoryScopeModeExplicit},
	}))
	require.Empty(t, svc.Recall(userCtx(t, 2, "eve"), "Comment livrer le projet Acme ?").Prompt)
}

func TestSharedScopeOffIsNeitherReadNorWritten(t *testing.T) {
	svc, _, tenantRepo := newMemoryHarness(t)
	tenantRepo.set(1, sharedCfg(nil))

	_, err := svc.CreateSharedItem(userCtx(t, 1, "admin"), team, types.MemoryKindFact, "Note d'équipe", 3)
	require.ErrorIs(t, err, ErrSharedScopeDisabled)
	_, err = svc.RememberShared(userCtx(t, 1, "bob"), types.MemoryScopeWorkspace,
		types.MemoryItem{Kind: types.MemoryKindFact, Content: "Note d'équipe", Origin: types.MemoryOriginExplicit})
	require.ErrorIs(t, err, ErrSharedScopeDisabled)
}

func TestApprovalHoldsSharedNotesUntilConfirmed(t *testing.T) {
	svc, _, tenantRepo := newMemoryHarness(t)
	tenantRepo.set(1, sharedCfg(map[string]types.MemoryScopePolicy{
		types.MemoryScopeWorkspace: {Mode: types.MemoryScopeModeExplicit, RequireApproval: true},
	}))
	bob := userCtx(t, 1, "bob")
	question := "Quel environnement de recette utiliser ?"

	item, err := svc.RememberShared(bob, types.MemoryScopeWorkspace, types.MemoryItem{
		Kind: types.MemoryKindFact, Content: "La recette se fait sur l'environnement staging-2",
		Importance: 4, Origin: types.MemoryOriginExplicit,
	})
	require.NoError(t, err)
	require.Equal(t, types.MemoryStatusPending, item.Status, "even an explicit request waits for an admin")
	require.Empty(t, svc.Recall(bob, question).Prompt, "pending notes are never injected")

	admin := userCtx(t, 1, "admin")
	pending, total, err := svc.ListSharedItems(admin, team, types.MemoryStatusPending, 10, 0)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)

	_, err = svc.ConfirmSharedItem(admin, team, pending[0].ID)
	require.NoError(t, err)
	require.Contains(t, svc.Recall(bob, question).Prompt, "staging-2")

	// Rejecting leaves a tombstone: the same note cannot be proposed again.
	other, err := svc.RememberShared(bob, types.MemoryScopeWorkspace, types.MemoryItem{
		Kind: types.MemoryKindFact, Content: "Les démos se font le vendredi", Origin: types.MemoryOriginExplicit,
	})
	require.NoError(t, err)
	require.NoError(t, svc.RejectSharedItem(admin, team, other.ID))
	_, err = svc.RememberShared(bob, types.MemoryScopeWorkspace, types.MemoryItem{
		Kind: types.MemoryKindFact, Content: "Les démos se font le vendredi", Origin: types.MemoryOriginExplicit,
	})
	require.ErrorIs(t, err, ErrPreviouslyForgotten)
}

func TestAgentNotesFollowTheAgent(t *testing.T) {
	svc, _, tenantRepo := newMemoryHarness(t)
	tenantRepo.set(1, sharedCfg(map[string]types.MemoryScopePolicy{
		types.MemoryScopeAgent: {Mode: types.MemoryScopeModeExplicit},
	}))
	support := types.SharedMemoryScopeRef{Scope: types.MemoryScopeAgent, Ref: "agent-support"}
	_, err := svc.CreateSharedItem(userCtx(t, 1, "admin"), support, types.MemoryKindFact,
		"Toujours demander le numéro de commande avant de répondre", 4)
	require.NoError(t, err)

	q := "Un client signale un colis perdu"
	withSupport := types.WithMemoryAgentID(userCtx(t, 1, "bob"), "agent-support")
	require.Contains(t, svc.Recall(withSupport, q).Prompt, `<shared_memory scope="agent">`)

	withSales := types.WithMemoryAgentID(userCtx(t, 1, "bob"), "agent-sales")
	require.Empty(t, svc.Recall(withSales, q).Prompt, "another agent does not see these notes")
	require.Empty(t, svc.Recall(userCtx(t, 1, "bob"), q).Prompt, "no agent, no agent memory")

	_, _, err = svc.ListSharedItems(userCtx(t, 1, "admin"),
		types.SharedMemoryScopeRef{Scope: types.MemoryScopeAgent}, "", 10, 0)
	require.ErrorIs(t, err, ErrInvalidSharedScope, "the agent scope needs an agent id")

	// An agent that opted out of memory neither reads nor writes shared notes.
	optedOut := types.WithMemoryDisabled(withSupport)
	require.Empty(t, svc.Recall(optedOut, q).Prompt)
}

func TestAutoExtractionProposesTeamNotesOnly(t *testing.T) {
	svc, tenantRepo, messages, models, _ := newExtractionHarness(t)
	tenantRepo.set(7, sharedCfg(map[string]types.MemoryScopePolicy{
		types.MemoryScopeWorkspace: {Mode: types.MemoryScopeModeAuto, RequireApproval: true},
	}))
	messages.messages = []*types.Message{
		{
			ID: "m1", SessionID: "s1", Role: "user",
			Content: "Chez nous, toute mise en prod passe par une revue de code à deux.",
		},
		{ID: "m2", SessionID: "s1", Role: "user", Content: "Et moi je préfère des réponses courtes."},
	}
	models.response = `{"memories":[
		{"action":"add","kind":"fact","topic":"mise en prod",
		 "content":"Toute mise en prod passe par une revue de code à deux",
		 "importance":4,"source":1,"share":"team"},
		{"action":"add","kind":"preference","topic":"style","content":"Préfère des réponses courtes",
		 "importance":4,"source":2}]}`

	err := svc.Handle(context.Background(), extractTask(t, types.MemoryExtractPayload{
		TenantID: 7, SubjectID: "web_user:alice", SessionID: "s1", MessageID: "m2", ChatModelID: "chat",
	}))
	require.NoError(t, err)
	require.Contains(t, models.lastPrompt, "Shared notes", "the model is told it may share")
	require.Contains(t, string(models.lastFormat), `"share"`)

	alice := userCtx(t, 7, "alice")
	personal, total, err := svc.ListItems(alice, "", 10, 0)
	require.NoError(t, err)
	require.Zero(t, total, "personal memory is explicit-only: the preference is not stored (%v)", personal)

	shared, total, err := svc.ListSharedItems(alice, team, types.MemoryStatusPending, 10, 0)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Contains(t, shared[0].Content, "revue de code")
	require.Equal(t, "m1", shared[0].SourceMessageID)
}

func TestPersonalOnlyExtractionPromptIsUnchanged(t *testing.T) {
	svc, tenantRepo, messages, models, _ := newExtractionHarness(t)
	tenantRepo.set(7, &types.MemoryConfig{Enabled: true, WriteMode: types.MemoryWriteAuto})
	messages.messages = []*types.Message{{ID: "m1", SessionID: "s1", Role: "user", Content: "Je code en Go"}}
	models.response = `{"memories":[]}`

	err := svc.Handle(context.Background(), extractTask(t, types.MemoryExtractPayload{
		TenantID: 7, SubjectID: "web_user:alice", SessionID: "s1", MessageID: "m1", ChatModelID: "chat",
	}))
	require.NoError(t, err)
	require.NotContains(t, models.lastPrompt, "Shared notes")
	require.JSONEq(t, string(extractionSchema), string(models.lastFormat))
}
