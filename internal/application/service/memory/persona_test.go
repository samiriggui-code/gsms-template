package memory

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

func newPersonaHarness(t *testing.T) (*Service, *stubTenantRepo, *stubModelService, *stubEnqueuer) {
	t.Helper()
	svc, tenantRepo, _, models, enqueuer := newScenesHarness(t)
	db := svc.scenes.db
	require.NoError(t, db.AutoMigrate(&types.MemoryPersona{}))
	return svc, tenantRepo, models, enqueuer
}

func personaCfg(policy *types.MemoryPersonaPolicy) *types.MemoryConfig {
	cfg := scenesCfg(nil, nil)
	cfg.Persona = policy
	return cfg
}

func rememberAll(ctx context.Context, t *testing.T, svc *Service, notes ...string) {
	t.Helper()
	for _, c := range notes {
		_, err := svc.Remember(ctx, types.MemoryItem{
			Kind: types.MemoryKindFact, Content: c, Origin: types.MemoryOriginExplicit,
		})
		require.NoError(t, err)
	}
}

func popPersonaTask(t *testing.T, enqueuer *stubEnqueuer, team bool) *asynq.Task {
	t.Helper()
	for task := enqueuer.pop(); task != nil; task = enqueuer.pop() {
		var payload types.MemoryPersonaPayload
		require.NoError(t, json.Unmarshal(task.Payload(), &payload))
		if task.Type() == types.TypeMemoryPersona && payload.Team == team {
			return task
		}
	}
	return nil
}

func TestPersonaIsOffByDefault(t *testing.T) {
	cfg := &types.MemoryConfig{Enabled: true}
	cfg.Normalize()
	require.False(t, cfg.Persona.Enabled)
	require.False(t, cfg.Persona.Team)
	require.Equal(t, types.DefaultPersonaMinNewNotes, cfg.Persona.MinNewNotes)

	svc, tenantRepo, _, enqueuer := newPersonaHarness(t)
	tenantRepo.set(1, personaCfg(nil))
	alice := userCtx(t, 1, "alice")
	rememberAll(alice, t, svc, "a", "b", "c", "d", "e")
	svc.MaybeSchedulePersona(alice)
	require.Nil(t, popPersonaTask(t, enqueuer, false))
	_, err := svc.GetPersona(alice, false)
	require.ErrorIs(t, err, ErrPersonaDisabled)
	require.NotContains(t, svc.Recall(alice, "bonjour").Prompt, "<user_profile>")
}

func TestPersonaColdStartGateAndRecall(t *testing.T) {
	svc, tenantRepo, models, enqueuer := newPersonaHarness(t)
	tenantRepo.set(1, personaCfg(&types.MemoryPersonaPolicy{Enabled: true, MinNewNotes: 2}))
	alice := userCtx(t, 1, "alice")

	rememberAll(alice, t, svc, "Je dirige Global-IT-SS")
	svc.MaybeSchedulePersona(alice)
	require.Nil(t, popPersonaTask(t, enqueuer, false), "too few notes for a profile")

	rememberAll(alice, t, svc,
		"Je préfère des réponses courtes et concrètes",
		"Je déploie sur un VPS Hostinger",
		"Je travaille surtout le soir",
	)
	svc.MaybeSchedulePersona(alice)
	task := popPersonaTask(t, enqueuer, false)
	require.NotNil(t, task, "cold start: a first profile is due")

	models.responseFor = map[string]string{
		"persona architect": "```markdown\n# Profil\n\n> **Archétype** : dirigeant pragmatique\n\n" +
			"## Chapitre 3 : Protocole\nRéponses courtes et concrètes.\n```",
	}
	require.NoError(t, svc.HandlePersona(context.Background(), task))
	require.Contains(t, models.lastPrompt, "Global-IT-SS")

	persona, err := svc.GetPersona(alice, false)
	require.NoError(t, err)
	require.NotNil(t, persona)
	require.True(t, strings.HasPrefix(persona.Content, "# Profil"), "the code fence is stripped")
	require.NotNil(t, persona.BuiltAt)
	require.Nil(t, persona.EditedAt)

	recall := svc.Recall(alice, "Peux-tu m'aider ?")
	require.Contains(t, recall.Prompt, "<user_profile>")
	require.True(t, strings.Index(recall.Prompt, "<user_profile>") < strings.Index(recall.Prompt+"<memory>", "<memory"),
		"the profile comes first")

	// Not enough new notes yet: nothing is scheduled.
	svc.MaybeSchedulePersona(alice)
	require.Nil(t, popPersonaTask(t, enqueuer, false))

	// Two new notes that only confirm the profile: the gate keeps it, no rewrite.
	rememberAll(alice, t, svc, "Je veux toujours du concret", "Pas de longs préambules")
	svc.MaybeSchedulePersona(alice)
	task = popPersonaTask(t, enqueuer, false)
	require.NotNil(t, task)
	models.responseFor = map[string]string{
		"decide whether new notes": `{"label":"reinforcement"}`,
		"persona architect":        "# Profil réécrit",
	}
	calls := models.callCount()
	require.NoError(t, svc.HandlePersona(context.Background(), task))
	require.Equal(t, calls+1, models.callCount(), "only the gate was asked")
	kept, err := svc.GetPersona(alice, false)
	require.NoError(t, err)
	require.Equal(t, persona.Content, kept.Content)

	// Two notes that contradict it: the gate asks for a rewrite.
	rememberAll(alice, t, svc, "Je veux maintenant des réponses détaillées", "Je travaille désormais le matin")
	svc.MaybeSchedulePersona(alice)
	task = popPersonaTask(t, enqueuer, false)
	require.NotNil(t, task)
	models.responseFor["decide whether new notes"] = `{"label":"conflict"}`
	require.NoError(t, svc.HandlePersona(context.Background(), task))
	rewritten, err := svc.GetPersona(alice, false)
	require.NoError(t, err)
	require.Equal(t, "# Profil réécrit", rewritten.Content)
	require.Contains(t, models.lastPrompt, "Current document", "an update starts from the current profile")
}

func TestPersonaEditedByHandIsKept(t *testing.T) {
	svc, tenantRepo, models, enqueuer := newPersonaHarness(t)
	tenantRepo.set(1, personaCfg(&types.MemoryPersonaPolicy{Enabled: true, MinNewNotes: 1}))
	alice := userCtx(t, 1, "alice")
	rememberAll(alice, t, svc, "a", "b", "c", "d")

	edited, err := svc.UpdatePersona(alice, false, "  # Mon profil, écrit à la main  ")
	require.NoError(t, err)
	require.Equal(t, "# Mon profil, écrit à la main", edited.Content)
	require.NotNil(t, edited.EditedAt)

	rememberAll(alice, t, svc, "e", "f")
	svc.MaybeSchedulePersona(alice)
	require.Nil(t, popPersonaTask(t, enqueuer, false), "an edited profile is not rewritten automatically")

	// An explicit rebuild replaces it.
	require.NoError(t, svc.RebuildPersona(alice, false))
	task := popPersonaTask(t, enqueuer, false)
	require.NotNil(t, task)
	models.responseFor = map[string]string{"persona architect": "# Profil régénéré"}
	require.NoError(t, svc.HandlePersona(context.Background(), task))
	got, err := svc.GetPersona(alice, false)
	require.NoError(t, err)
	require.Equal(t, "# Profil régénéré", got.Content)
	require.Nil(t, got.EditedAt)

	require.NoError(t, svc.DeletePersona(alice, false))
	gone, err := svc.GetPersona(alice, false)
	require.NoError(t, err)
	require.Nil(t, gone)

	_, err = svc.UpdatePersona(alice, false, strings.Repeat("x", types.MemoryPersonaEditMaxRunes+1))
	require.Error(t, err)
}

func TestTeamDoctrineUsesTeamScopeAndPrompt(t *testing.T) {
	svc, tenantRepo, models, enqueuer := newPersonaHarness(t)
	tenantRepo.set(1, personaCfg(&types.MemoryPersonaPolicy{Team: true}))
	admin := userCtx(t, 1, "admin")
	ref := types.SharedMemoryScopeRef{Scope: types.MemoryScopeWorkspace}
	for _, c := range []string{
		"Toute suppression passe par l'accord explicite du dirigeant",
		"Chaque changement passe par une branche et une PR",
		"On n'écrit jamais de secret dans le dépôt",
		"On déploie depuis le PC du dirigeant, jamais depuis la CI",
	} {
		_, err := svc.CreateSharedItem(admin, ref, types.MemoryKindFact, c, 3)
		require.NoError(t, err)
	}
	svc.MaybeSchedulePersona(admin)
	task := popPersonaTask(t, enqueuer, true)
	require.NotNil(t, task, "the team doctrine is due")
	require.Nil(t, enqueuer.pop(), "personal profiles are off: nothing else is queued")

	models.responseFor = map[string]string{"operating doctrine": "# Doctrine\n- Tout passe par une PR"}
	require.NoError(t, svc.HandlePersona(context.Background(), task))
	doctrine, err := svc.GetPersona(admin, true)
	require.NoError(t, err)
	require.Contains(t, doctrine.Content, "Tout passe par une PR")
	require.Contains(t, svc.Recall(userCtx(t, 1, "bob"), "on livre ?").Prompt, "<team_doctrine>")

	// Without the team scope, there is no doctrine.
	cfg := personaCfg(&types.MemoryPersonaPolicy{Team: true})
	cfg.Scopes = nil
	tenantRepo.set(1, cfg)
	_, err = svc.GetPersona(admin, true)
	require.ErrorIs(t, err, ErrPersonaDisabled)
}

func TestPersonaGateAndCleanup(t *testing.T) {
	require.Equal(t, personaChangeConflict, parsePersonaGate(`{"label":"conflict"}`))
	require.Equal(t, personaChangeNone, parsePersonaGate(`ok {"label":"none"} done`))
	require.Equal(t, personaChangeNewRule, parsePersonaGate("garbage"), "unreadable means rewrite")
	require.True(t, personaChangeNeedsRewrite(personaChangeBoundary))
	require.False(t, personaChangeNeedsRewrite(personaChangeReinforcement))

	long := "# Doctrine\n" + strings.Repeat("- une règle assez longue pour remplir la page\n", 60)
	cut := cleanPersona(long, true)
	require.LessOrEqual(t, len([]rune(cut)), types.MemoryDoctrineMaxRunes)
	require.False(t, strings.HasSuffix(cut, "remplir"), "cut at a line end")
}
