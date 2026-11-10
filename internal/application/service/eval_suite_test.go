package service

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type evalSessions struct {
	interfaces.SessionService
	mu      sync.Mutex
	agentQA int
	quickQA int
}

func (f *evalSessions) AgentQA(ctx context.Context, req *types.QARequest, bus *event.EventBus) error {
	f.mu.Lock()
	f.agentQA++
	f.mu.Unlock()
	if req.Query == "boom" {
		return errors.New("model unavailable")
	}
	_ = bus.Emit(ctx, event.Event{Type: event.EventAgentFinalAnswer, Data: event.AgentFinalAnswerData{
		Content: "Le délai de rétractation est de 14 jours calendaires.", Done: true,
	}})
	return bus.Emit(ctx, event.Event{Type: event.EventAgentComplete, Data: event.AgentCompleteData{
		FinalAnswer: "Le délai de rétractation est de 14 jours calendaires.",
		KnowledgeRefs: []interface{}{&types.SearchResult{
			KnowledgeID: "k-1", KnowledgeTitle: "Conditions générales de vente",
		}},
		Usage: &types.TokenUsage{TotalTokens: 120},
	}})
}

func (f *evalSessions) KnowledgeQA(ctx context.Context, _ *types.QARequest, bus *event.EventBus) error {
	f.mu.Lock()
	f.quickQA++
	f.mu.Unlock()
	_ = bus.Emit(ctx, event.Event{Type: event.EventAgentReferences, Data: event.AgentReferencesData{
		References: []*types.SearchResult{{KnowledgeID: "k-2", KnowledgeFilename: "tarifs.pdf"}},
	}})
	return bus.Emit(ctx, event.Event{Type: event.EventAgentFinalAnswer, Data: event.AgentFinalAnswerData{
		Content: "Je ne sais pas.", Done: true,
	}})
}

type evalSessionRepo struct {
	interfaces.SessionRepository
	created []*types.Session
}

func (f *evalSessionRepo) Create(_ context.Context, s *types.Session) (*types.Session, error) {
	s.ID = uuid.NewString()
	f.created = append(f.created, s)
	return s, nil
}

type evalMessages struct {
	interfaces.MessageRepository
	mu   sync.Mutex
	rows map[string]*types.Message
}

func (f *evalMessages) CreateMessage(_ context.Context, m *types.Message) (*types.Message, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m.ID = uuid.NewString()
	f.rows[m.ID] = m
	return m, nil
}

func (f *evalMessages) UpdateMessage(_ context.Context, m *types.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rows[m.ID] = m
	return nil
}

type evalAgents struct {
	interfaces.CustomAgentService
	agent *types.CustomAgent
}

func (f *evalAgents) GetAgentByID(_ context.Context, id string) (*types.CustomAgent, error) {
	if id != f.agent.ID {
		return nil, errors.New("agent not found")
	}
	return f.agent, nil
}

type evalJudge struct {
	output string
}

func (f *evalJudge) Chat(context.Context, []chat.Message, *chat.ChatOptions) (*types.ChatResponse, error) {
	return &types.ChatResponse{Content: f.output}, nil
}

func (f *evalJudge) ChatStream(
	context.Context, []chat.Message, *chat.ChatOptions,
) (<-chan types.StreamResponse, error) {
	return nil, nil
}

func (f *evalJudge) GetModelName() string { return "judge" }
func (f *evalJudge) GetModelID() string   { return "model-1" }

type evalModels struct {
	interfaces.ModelService
	judge *evalJudge
}

func (f *evalModels) GetChatModel(context.Context, string) (chat.Chat, error) { return f.judge, nil }

type evalFixture struct {
	svc      *EvalSuiteService
	sessions *evalSessions
	repo     *evalSessionRepo
	agent    *types.CustomAgent
	ctx      context.Context
}

func newEvalFixture(t *testing.T) *evalFixture {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "eval.db")+"?_busy_timeout=5000"),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	raw, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = raw.Close() })
	require.NoError(t, db.AutoMigrate(&types.EvalSet{}, &types.EvalCase{}, &types.EvalRun{}, &types.EvalResult{}))
	agent := &types.CustomAgent{ID: "agent-1", Name: "Support"}
	agent.Config.AgentMode = types.AgentModeSmartReasoning
	agent.Config.ModelID = "model-1"
	f := &evalFixture{
		sessions: &evalSessions{}, repo: &evalSessionRepo{}, agent: agent,
		ctx: context.WithValue(context.Background(), types.UserIDContextKey, "user-1"),
	}
	f.svc = NewEvalSuiteService(db, f.sessions, f.repo, &evalMessages{rows: map[string]*types.Message{}},
		&evalAgents{agent: agent},
		&evalModels{judge: &evalJudge{output: `{"score": 4, "reason": "Juste."}`}})
	return f
}

func (f *evalFixture) waitRun(t *testing.T, runID string) *types.EvalRun {
	t.Helper()
	var run *types.EvalRun
	require.Eventually(t, func() bool {
		r, err := f.svc.GetRun(f.ctx, 7, runID)
		require.NoError(t, err)
		run = r
		return r.Status != types.EvalRunRunning
	}, 5*time.Second, 20*time.Millisecond)
	return run
}

func TestEvalSuiteRunsEachQuestionAndScoresIt(t *testing.T) {
	f := newEvalFixture(t)
	set, err := f.svc.CreateSet(f.ctx, 7, "user-1", &EvalSetInput{
		Name: " CGV ", AgentID: "agent-1",
		Cases: []*types.EvalCase{
			{
				Question:        "Quel est le délai de rétractation ?",
				ExpectedAnswer:  "14 jours calendaires de délai de rétractation",
				ExpectedSources: types.StringArray{"conditions generales", ""},
			},
			{Question: "  "},
			{Question: "boom", ExpectedAnswer: "rien"},
			{Question: "Quels sont les tarifs ?", ExpectedSources: types.StringArray{"grille"}},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "CGV", set.Name)
	require.Len(t, set.Cases, 3, "a blank question is dropped")
	require.Equal(t, types.StringArray{"conditions generales"}, set.Cases[0].ExpectedSources)

	run, err := f.svc.StartRun(f.ctx, 7, "user-1", set.ID, true)
	require.NoError(t, err)
	run = f.waitRun(t, run.ID)

	require.Equal(t, types.EvalRunSucceeded, run.Status)
	require.Equal(t, "Support", run.AgentName)
	require.Len(t, run.Results, 3)
	first := run.Results[0]
	require.Equal(t, []string{"Conditions générales de vente"}, []string(first.Sources))
	require.True(t, *first.SourceHit)
	require.InDelta(t, 1.0, *first.Coverage, 0.001)
	require.Equal(t, 4, *first.JudgeScore)
	require.Equal(t, 120, first.Tokens)
	require.Equal(t, "model unavailable", run.Results[1].Error)
	require.Nil(t, run.Results[2].Coverage, "no expected answer, no coverage")
	require.False(t, *run.Results[2].SourceHit)

	require.Equal(t, 2, run.Summary.Answered)
	require.Equal(t, 1, run.Summary.Failed)
	require.Equal(t, 1, run.Summary.SourceHits)
	require.Equal(t, 2, run.Summary.SourceChecked)
	require.InDelta(t, 4.0, run.Summary.AvgJudge, 0.001)
	require.Equal(t, 240, run.Summary.TotalTokens)

	for _, s := range f.repo.created {
		require.Equal(t, types.SessionKindEvaluation, s.Kind, "test questions never show in conversations")
		require.Equal(t, "user-1", s.UserID)
	}

	sets, err := f.svc.ListSets(f.ctx, 7)
	require.NoError(t, err)
	require.Len(t, sets, 1)
	require.Equal(t, 3, sets[0].CaseCount)
	require.Equal(t, run.ID, sets[0].LastRun.ID)
}

func TestEvalSuiteUsesTheQuickAnswerPathForNonAgentModes(t *testing.T) {
	f := newEvalFixture(t)
	f.agent.Config.AgentMode = "quick-answer"
	set, err := f.svc.CreateSet(f.ctx, 7, "user-1", &EvalSetInput{
		Name: "Tarifs", AgentID: "agent-1",
		Cases: []*types.EvalCase{{Question: "Tarifs ?", ExpectedSources: types.StringArray{"tarifs"}}},
	})
	require.NoError(t, err)
	run, err := f.svc.StartRun(f.ctx, 7, "user-1", set.ID, false)
	require.NoError(t, err)
	run = f.waitRun(t, run.ID)
	require.Equal(t, 1, f.sessions.quickQA)
	require.Equal(t, 0, f.sessions.agentQA)
	require.Equal(t, "Je ne sais pas.", run.Results[0].Answer)
	require.True(t, *run.Results[0].SourceHit)
	require.Nil(t, run.Results[0].JudgeScore)
}

func TestEvalSuiteGuardsTheWorkspaceAndTheInput(t *testing.T) {
	f := newEvalFixture(t)
	_, err := f.svc.CreateSet(f.ctx, 7, "u", &EvalSetInput{Name: "x", AgentID: "other"})
	require.ErrorIs(t, err, ErrEvalInvalid)
	_, err = f.svc.CreateSet(f.ctx, 7, "u", &EvalSetInput{Name: "", AgentID: "agent-1"})
	require.ErrorIs(t, err, ErrEvalInvalid)

	set, err := f.svc.CreateSet(f.ctx, 7, "u", &EvalSetInput{Name: "x", AgentID: "agent-1"})
	require.NoError(t, err)
	_, err = f.svc.GetSet(f.ctx, 8, set.ID)
	require.ErrorIs(t, err, ErrEvalSetNotFound, "another workspace cannot read it")
	_, err = f.svc.StartRun(f.ctx, 7, "u", set.ID, false)
	require.ErrorIs(t, err, ErrEvalInvalid, "a set without questions cannot run")

	updated, err := f.svc.UpdateSet(f.ctx, 7, set.ID, &EvalSetInput{
		Name: "y", AgentID: "agent-1",
		Cases: []*types.EvalCase{{Question: "Q1"}, {Question: "Q2"}},
	})
	require.NoError(t, err)
	require.Equal(t, "y", updated.Name)
	require.Len(t, updated.Cases, 2)
	require.Equal(t, 1, updated.Cases[1].Position)

	require.NoError(t, f.svc.DeleteSet(f.ctx, 7, set.ID))
	_, err = f.svc.GetSet(f.ctx, 7, set.ID)
	require.ErrorIs(t, err, ErrEvalSetNotFound)
}

func TestEvalSuiteMarksARunLeftByARestartAsFailed(t *testing.T) {
	f := newEvalFixture(t)
	set, err := f.svc.CreateSet(f.ctx, 7, "u", &EvalSetInput{
		Name: "x", AgentID: "agent-1",
		Cases: []*types.EvalCase{{Question: "Q"}},
	})
	require.NoError(t, err)
	stale := &types.EvalRun{
		ID: uuid.NewString(), SetID: set.ID, TenantID: 7, Status: types.EvalRunRunning,
		CreatedAt: time.Now(),
	}
	require.NoError(t, f.svc.db.Create(stale).Error)

	run, err := f.svc.GetRun(f.ctx, 7, stale.ID)
	require.NoError(t, err)
	require.Equal(t, types.EvalRunFailed, run.Status)
	require.Contains(t, run.Error, "interrupted")

	_, err = f.svc.StartRun(f.ctx, 7, "u", set.ID, false)
	require.NoError(t, err, "the interrupted run no longer blocks a new one")
}
