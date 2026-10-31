package memory

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

func newScenesHarness(t *testing.T) (
	*Service, *stubTenantRepo, *stubMessageRepo, *stubModelService, *stubEnqueuer,
) {
	t.Helper()
	svc, db, tenantRepo := newMemoryHarness(t)
	require.NoError(t, db.AutoMigrate(&types.MemoryProject{}, &types.MemoryProjectSession{},
		&types.MemoryTheme{}, &types.MemoryThemesState{}))
	messages := &stubMessageRepo{}
	models := &stubModelService{}
	enqueuer := &stubEnqueuer{}
	svc.messageRepo, svc.modelService, svc.enqueuer = messages, models, enqueuer
	svc.scenes = &sceneRepository{db: db}
	return svc, tenantRepo, messages, models, enqueuer
}

func scenesCfg(projects *types.MemoryProjectsPolicy, themes *types.MemoryThemesPolicy) *types.MemoryConfig {
	return &types.MemoryConfig{
		Enabled: true, WriteMode: types.MemoryWriteExplicitOnly, ExtractModelID: "chat",
		Projects: projects, Themes: themes,
		Scopes: map[string]types.MemoryScopePolicy{types.MemoryScopeWorkspace: {Mode: types.MemoryScopeModeExplicit}},
	}
}

func TestLayerTwoIsOffByDefault(t *testing.T) {
	cfg := &types.MemoryConfig{Enabled: true}
	cfg.Normalize()
	require.False(t, cfg.Projects.Enabled)
	require.False(t, cfg.Themes.Enabled)
	require.Equal(t, types.DefaultMaxMemoryThemes, cfg.Themes.MaxThemes)

	svc, tenantRepo, _, _, _ := newScenesHarness(t)
	tenantRepo.set(1, &types.MemoryConfig{Enabled: true})
	_, err := svc.CreateProject(userCtx(t, 1, "admin"), &types.MemoryProjectRequest{Name: "Acme"})
	require.ErrorIs(t, err, ErrProjectsDisabled)
}

func TestProjectsCRUDAndAgentBinding(t *testing.T) {
	svc, tenantRepo, _, _, _ := newScenesHarness(t)
	tenantRepo.set(1, scenesCfg(&types.MemoryProjectsPolicy{Enabled: true}, nil))
	admin := userCtx(t, 1, "admin")

	_, err := svc.CreateProject(admin, &types.MemoryProjectRequest{Name: "  "})
	require.ErrorIs(t, err, ErrProjectInvalid)

	acme, err := svc.CreateProject(admin, &types.MemoryProjectRequest{Name: "Refonte Acme", AgentID: "agent-acme"})
	require.NoError(t, err)
	_, err = svc.CreateProject(admin, &types.MemoryProjectRequest{Name: "Autre", AgentID: "agent-acme"})
	require.ErrorIs(t, err, ErrAgentHasProject, "an agent feeds one project")

	brief := "## Objectif\n- Livrer le nouveau site"
	updated, err := svc.UpdateProject(admin, acme.ID, &types.MemoryProjectRequest{
		Name: "Refonte Acme", AgentID: "agent-acme", Brief: &brief,
	})
	require.NoError(t, err)
	require.NotNil(t, updated.BriefEditedAt)

	// Another workspace sees nothing.
	tenantRepo.set(2, scenesCfg(&types.MemoryProjectsPolicy{Enabled: true}, nil))
	others, err := svc.ListProjects(userCtx(t, 2, "eve"))
	require.NoError(t, err)
	require.Empty(t, others)
	_, _, err = svc.GetProject(userCtx(t, 2, "eve"), acme.ID)
	require.ErrorIs(t, err, ErrProjectNotFound)

	require.NoError(t, svc.DeleteProject(admin, acme.ID))
	list, err := svc.ListProjects(admin)
	require.NoError(t, err)
	require.Empty(t, list)
}

func TestProjectBriefFollowsAgentConversations(t *testing.T) {
	svc, tenantRepo, messages, models, enqueuer := newScenesHarness(t)
	tenantRepo.set(1, scenesCfg(&types.MemoryProjectsPolicy{Enabled: true, AutoUpdate: true}, nil))
	admin := userCtx(t, 1, "admin")
	project, err := svc.CreateProject(admin, &types.MemoryProjectRequest{Name: "Refonte Acme", AgentID: "agent-acme"})
	require.NoError(t, err)

	base := time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC)
	messages.set("conv-1", []*types.Message{
		{
			ID: "a", SessionID: "conv-1", Role: "user",
			Content: "On a validé la maquette V2 avec le client", CreatedAt: base,
		},
		{ID: "b", SessionID: "conv-1", Role: "assistant", Content: "Noté.", CreatedAt: base.Add(time.Minute)},
	})

	bob := types.WithMemoryAgentID(userCtx(t, 1, "bob"), "agent-acme")
	svc.ObserveProjectTurn(bob, "conv-1")
	task := enqueuer.pop()
	require.NotNil(t, task, "a brief update is scheduled")
	require.Equal(t, types.TypeMemoryProjectBrief, task.Type())

	_, sessions, err := svc.GetProject(admin, project.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"conv-1"}, sessions, "the agent's conversation is linked to the project")

	models.response = "## Décisions\n- Maquette V2 validée par le client (2026-10-30)"
	require.NoError(t, svc.HandleProjectBrief(context.Background(), task))
	require.Contains(t, models.lastPrompt, "maquette V2")

	got, _, err := svc.GetProject(admin, project.ID)
	require.NoError(t, err)
	require.Contains(t, got.Brief, "Maquette V2 validée")
	require.Nil(t, got.PendingSince)

	// The brief is injected into that conversation, and into any other turn with the agent.
	inConv := types.WithSessionID(userCtx(t, 1, "bob"), "conv-1")
	require.Contains(t, svc.Recall(inConv, "On en est où ?").Prompt, `<project_brief name="Refonte Acme">`)
	require.Contains(t, svc.Recall(bob, "On en est où ?").Prompt, "Maquette V2")
	require.NotContains(t, svc.Recall(userCtx(t, 1, "bob"), "On en est où ?").Prompt, "project_brief",
		"no project, no brief")

	// A second run only folds in what is new: nothing new, no model call.
	calls := models.callCount()
	require.NoError(t, svc.HandleProjectBrief(context.Background(), task))
	require.Equal(t, calls, models.callCount())
}

func TestThemesAreGroupedAndRecalled(t *testing.T) {
	svc, tenantRepo, _, models, enqueuer := newScenesHarness(t)
	tenantRepo.set(1, scenesCfg(nil, &types.MemoryThemesPolicy{Enabled: true, MaxThemes: 3}))
	alice := userCtx(t, 1, "alice")
	for _, c := range []string{
		"Le client Acme veut un site en trois langues",
		"Le site Acme doit être livré en mars",
		"Acme utilise WordPress",
		"Je prépare une formation Go pour l'équipe",
	} {
		_, err := svc.Remember(alice, types.MemoryItem{
			Kind: types.MemoryKindFact, Content: c, Origin: types.MemoryOriginExplicit,
		})
		require.NoError(t, err)
	}

	svc.MaybeScheduleThemes(alice)
	task := enqueuer.pop()
	require.NotNil(t, task)
	require.Equal(t, types.TypeMemoryThemes, task.Type())
	// The team scope is on, so its space is regrouped too; it has too few notes for themes.
	teamTask := enqueuer.pop()
	require.NotNil(t, teamTask, "the team scope is regrouped as well")
	require.NoError(t, svc.HandleThemes(context.Background(), teamTask))

	models.response = `{"themes":[
		{"title":"Projet site Acme",
		 "summary":"Site Acme multilingue sous WordPress, livraison en mars.","items":[0,1,2]},
		{"title":"Bruit","summary":"Un seul élément.","items":[3]}]}`
	require.NoError(t, svc.HandleThemes(context.Background(), task))

	themes, err := svc.ListThemes(alice)
	require.NoError(t, err)
	require.Len(t, themes, 1, "a theme must rest on at least two notes")
	require.Equal(t, 3, themes[0].ItemCount)

	recall := svc.Recall(alice, "Où en est le site Acme ?")
	require.Contains(t, recall.Prompt, "<memory_themes>")
	require.Contains(t, recall.Prompt, "Projet site Acme")

	// Rebuilt recently: the periodic trigger waits for the interval.
	svc.MaybeScheduleThemes(alice)
	require.Nil(t, enqueuer.pop())
	// A forced rebuild does not.
	require.NoError(t, svc.RebuildThemes(alice, false))
	forced := enqueuer.pop()
	require.NotNil(t, forced)
	var payload types.MemoryThemesPayload
	require.NoError(t, json.Unmarshal(forced.Payload(), &payload))
	require.True(t, payload.Force)
}

func TestThemesOffAddsNothing(t *testing.T) {
	svc, tenantRepo, _, _, enqueuer := newScenesHarness(t)
	tenantRepo.set(1, scenesCfg(nil, nil))
	alice := userCtx(t, 1, "alice")
	svc.MaybeScheduleThemes(alice)
	require.Nil(t, enqueuer.pop())
	require.ErrorIs(t, svc.RebuildThemes(alice, false), ErrThemesDisabled)
	require.NoError(t, svc.HandleThemes(context.Background(), asynq.NewTask(types.TypeMemoryThemes,
		[]byte(`{"tenant_id":1,"subject_id":"web_user:alice","force":true}`))))
}
