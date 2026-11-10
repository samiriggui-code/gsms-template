package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Tencent/WeKnora/internal/evalsuite"
	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Errors the eval suite handler maps to HTTP statuses.
var (
	ErrEvalSetNotFound = errors.New("test set not found")
	ErrEvalRunNotFound = errors.New("test run not found")
	ErrEvalRunBusy     = errors.New("a run of this test set is already in progress")
	ErrEvalInvalid     = errors.New("invalid test set")
)

// evalCaseTimeout bounds one question: an agent that loops does not hold the
// whole run.
const evalCaseTimeout = 4 * time.Minute

// EvalSetInput is what a caller sends to create or replace a test set.
type EvalSetInput struct {
	Name    string            `json:"name"`
	AgentID string            `json:"agent_id"`
	Cases   []*types.EvalCase `json:"cases"`
}

// EvalSuiteService keeps the workspace's reference questions, runs them
// through an agent exactly as a chat would, and records the scores.
type EvalSuiteService struct {
	db       *gorm.DB
	sessions interfaces.SessionService
	sessRepo interfaces.SessionRepository
	messages interfaces.MessageRepository
	agents   interfaces.CustomAgentService
	models   interfaces.ModelService

	mu     sync.Mutex
	active map[string]bool // run IDs executing in this process
	now    func() time.Time
}

// NewEvalSuiteService builds the service.
func NewEvalSuiteService(
	db *gorm.DB,
	sessions interfaces.SessionService,
	sessRepo interfaces.SessionRepository,
	messages interfaces.MessageRepository,
	agents interfaces.CustomAgentService,
	models interfaces.ModelService,
) *EvalSuiteService {
	return &EvalSuiteService{
		db: db, sessions: sessions, sessRepo: sessRepo, messages: messages, agents: agents, models: models,
		active: map[string]bool{}, now: time.Now,
	}
}

// validate normalizes the input and reports the first problem.
func (in *EvalSetInput) validate() error {
	in.Name = strings.TrimSpace(in.Name)
	in.AgentID = strings.TrimSpace(in.AgentID)
	if in.Name == "" || len([]rune(in.Name)) > types.MaxEvalSetNameRunes {
		return fmt.Errorf("%w: the name is required, %d characters at most", ErrEvalInvalid, types.MaxEvalSetNameRunes)
	}
	if in.AgentID == "" {
		return fmt.Errorf("%w: choose the agent to test", ErrEvalInvalid)
	}
	if len(in.Cases) > types.MaxEvalCases {
		return fmt.Errorf("%w: %d questions at most", ErrEvalInvalid, types.MaxEvalCases)
	}
	kept := make([]*types.EvalCase, 0, len(in.Cases))
	for _, c := range in.Cases {
		if c == nil {
			continue
		}
		c.Normalize()
		if c.Question == "" {
			continue
		}
		if len([]rune(c.Question)) > types.MaxEvalQuestionRunes ||
			len([]rune(c.ExpectedAnswer)) > types.MaxEvalExpectedAnswerRunes ||
			len(c.ExpectedSources) > types.MaxEvalExpectedSources {
			return fmt.Errorf("%w: a question, its expected answer or its sources are too long", ErrEvalInvalid)
		}
		kept = append(kept, c)
	}
	in.Cases = kept
	return nil
}

// ListSets returns the workspace's sets with their question count and last run.
func (s *EvalSuiteService) ListSets(ctx context.Context, tenantID uint64) ([]*types.EvalSet, error) {
	var sets []*types.EvalSet
	if err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).
		Order("updated_at DESC").Find(&sets).Error; err != nil {
		return nil, err
	}
	for _, set := range sets {
		var count int64
		if err := s.db.WithContext(ctx).Model(&types.EvalCase{}).Where("set_id = ?", set.ID).
			Count(&count).Error; err != nil {
			return nil, err
		}
		set.CaseCount = int(count)
		var last types.EvalRun
		err := s.db.WithContext(ctx).Where("set_id = ?", set.ID).Order("created_at DESC").Limit(1).Find(&last).Error
		if err != nil {
			return nil, err
		}
		if last.ID != "" {
			s.settleInterrupted(ctx, &last)
			set.LastRun = &last
		}
	}
	return sets, nil
}

// GetSet returns a set with its questions in order.
func (s *EvalSuiteService) GetSet(ctx context.Context, tenantID uint64, id string) (*types.EvalSet, error) {
	var set types.EvalSet
	err := s.db.WithContext(ctx).Where("id = ? AND tenant_id = ?", id, tenantID).First(&set).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrEvalSetNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Where("set_id = ?", id).Order("position ASC").Find(&set.Cases).Error; err != nil {
		return nil, err
	}
	set.CaseCount = len(set.Cases)
	return &set, nil
}

// CreateSet stores a new set and its questions.
func (s *EvalSuiteService) CreateSet(
	ctx context.Context, tenantID uint64, userID string, in *EvalSetInput,
) (*types.EvalSet, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}
	if err := s.checkAgent(ctx, in.AgentID); err != nil {
		return nil, err
	}
	now := s.now()
	set := &types.EvalSet{
		ID: uuid.NewString(), TenantID: tenantID, Name: in.Name, AgentID: in.AgentID,
		CreatedBy: shortID(userID), CreatedAt: now, UpdatedAt: now,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(set).Error; err != nil {
			return err
		}
		return s.writeCases(tx, set, in.Cases, now)
	})
	if err != nil {
		return nil, err
	}
	return s.GetSet(ctx, tenantID, set.ID)
}

// UpdateSet renames a set, changes its agent and replaces its questions.
// Past runs keep the questions they ran.
func (s *EvalSuiteService) UpdateSet(
	ctx context.Context, tenantID uint64, id string, in *EvalSetInput,
) (*types.EvalSet, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}
	set, err := s.GetSet(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if err := s.checkAgent(ctx, in.AgentID); err != nil {
		return nil, err
	}
	now := s.now()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&types.EvalSet{}).Where("id = ?", set.ID).Updates(map[string]any{
			"name": in.Name, "agent_id": in.AgentID, "updated_at": now,
		}).Error; err != nil {
			return err
		}
		if err := tx.Where("set_id = ?", set.ID).Delete(&types.EvalCase{}).Error; err != nil {
			return err
		}
		return s.writeCases(tx, set, in.Cases, now)
	})
	if err != nil {
		return nil, err
	}
	return s.GetSet(ctx, tenantID, id)
}

// DeleteSet removes a set with its questions, runs and results.
func (s *EvalSuiteService) DeleteSet(ctx context.Context, tenantID uint64, id string) error {
	if _, err := s.GetSet(ctx, tenantID, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var runIDs []string
		if err := tx.Model(&types.EvalRun{}).Where("set_id = ?", id).Pluck("id", &runIDs).Error; err != nil {
			return err
		}
		if len(runIDs) > 0 {
			if err := tx.Where("run_id IN ?", runIDs).Delete(&types.EvalResult{}).Error; err != nil {
				return err
			}
		}
		for _, model := range []any{&types.EvalRun{}, &types.EvalCase{}} {
			if err := tx.Where("set_id = ?", id).Delete(model).Error; err != nil {
				return err
			}
		}
		return tx.Where("id = ?", id).Delete(&types.EvalSet{}).Error
	})
}

func (s *EvalSuiteService) writeCases(tx *gorm.DB, set *types.EvalSet, cases []*types.EvalCase, now time.Time) error {
	for i, c := range cases {
		c.ID = uuid.NewString()
		c.SetID = set.ID
		c.TenantID = set.TenantID
		c.Position = i
		c.CreatedAt = now
		if c.ExpectedSources == nil {
			c.ExpectedSources = types.StringArray{}
		}
		if err := tx.Create(c).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *EvalSuiteService) checkAgent(ctx context.Context, agentID string) error {
	if s.agents == nil {
		return nil
	}
	if _, err := s.agents.GetAgentByID(ctx, agentID); err != nil {
		return fmt.Errorf("%w: the agent is not available in this workspace", ErrEvalInvalid)
	}
	return nil
}

// ListRuns returns the runs of a set, newest first, without their results.
func (s *EvalSuiteService) ListRuns(ctx context.Context, tenantID uint64, setID string) ([]*types.EvalRun, error) {
	if _, err := s.GetSet(ctx, tenantID, setID); err != nil {
		return nil, err
	}
	var runs []*types.EvalRun
	if err := s.db.WithContext(ctx).Where("set_id = ? AND tenant_id = ?", setID, tenantID).
		Order("created_at DESC").Limit(50).Find(&runs).Error; err != nil {
		return nil, err
	}
	for _, run := range runs {
		s.settleInterrupted(ctx, run)
	}
	return runs, nil
}

// GetRun returns a run with its results in question order.
func (s *EvalSuiteService) GetRun(ctx context.Context, tenantID uint64, runID string) (*types.EvalRun, error) {
	var run types.EvalRun
	err := s.db.WithContext(ctx).Where("id = ? AND tenant_id = ?", runID, tenantID).First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrEvalRunNotFound
	}
	if err != nil {
		return nil, err
	}
	s.settleInterrupted(ctx, &run)
	if err := s.db.WithContext(ctx).Where("run_id = ?", runID).Order("position ASC").
		Find(&run.Results).Error; err != nil {
		return nil, err
	}
	return &run, nil
}

// settleInterrupted marks failed a run left running by a server restart.
func (s *EvalSuiteService) settleInterrupted(ctx context.Context, run *types.EvalRun) {
	if run.Status != types.EvalRunRunning {
		return
	}
	s.mu.Lock()
	running := s.active[run.ID]
	s.mu.Unlock()
	if running {
		return
	}
	now := s.now()
	run.Status, run.FinishedAt = types.EvalRunFailed, &now
	run.Error = "interrupted: the server restarted during the run"
	_ = s.db.WithContext(ctx).Model(&types.EvalRun{}).Where("id = ? AND status = ?", run.ID, types.EvalRunRunning).
		Updates(map[string]any{"status": run.Status, "error": run.Error, "finished_at": now}).Error
}

// StartRun records a run of the set and executes it in the background. ctx
// must carry the caller's workspace and identity: each question runs as them.
func (s *EvalSuiteService) StartRun(
	ctx context.Context, tenantID uint64, userID, setID string, useJudge bool,
) (*types.EvalRun, error) {
	set, err := s.GetSet(ctx, tenantID, setID)
	if err != nil {
		return nil, err
	}
	if len(set.Cases) == 0 {
		return nil, fmt.Errorf("%w: add at least one question", ErrEvalInvalid)
	}
	agent, err := s.agents.GetAgentByID(ctx, set.AgentID)
	if err != nil || agent == nil {
		return nil, fmt.Errorf("%w: the agent is not available in this workspace", ErrEvalInvalid)
	}
	runs, err := s.ListRuns(ctx, tenantID, setID)
	if err != nil {
		return nil, err
	}
	for _, r := range runs {
		if r.Status == types.EvalRunRunning {
			return nil, ErrEvalRunBusy
		}
	}
	run := &types.EvalRun{
		ID: uuid.NewString(), SetID: set.ID, TenantID: tenantID, AgentID: agent.ID, AgentName: agent.Name,
		Status: types.EvalRunRunning, UseJudge: useJudge, Total: len(set.Cases), StartedBy: shortID(userID),
		CreatedAt: s.now(),
	}
	if err := s.db.WithContext(ctx).Create(run).Error; err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.active[run.ID] = true
	s.mu.Unlock()
	go s.execute(context.WithoutCancel(ctx), run, set, agent)
	return run, nil
}

func (s *EvalSuiteService) execute(
	ctx context.Context, run *types.EvalRun, set *types.EvalSet, agent *types.CustomAgent,
) {
	defer func() {
		s.mu.Lock()
		delete(s.active, run.ID)
		s.mu.Unlock()
	}()
	var judge chat.Chat
	if run.UseJudge {
		judge = s.judgeModel(ctx, agent)
	}
	results := make([]*types.EvalResult, 0, len(set.Cases))
	runErr := ""
	func() {
		defer func() {
			if p := recover(); p != nil {
				runErr = fmt.Sprintf("the run stopped unexpectedly: %v", p)
				logger.Errorf(ctx, "Eval run %s panicked: %v", run.ID, p)
			}
		}()
		for _, c := range set.Cases {
			result := s.runCase(ctx, run, set, agent, c, judge)
			results = append(results, result)
			if err := s.db.WithContext(ctx).Create(result).Error; err != nil {
				logger.Errorf(ctx, "Eval run %s: failed to save a result: %v", run.ID, err)
			}
			_ = s.db.WithContext(ctx).Model(&types.EvalRun{}).Where("id = ?", run.ID).
				Update("finished", len(results)).Error
		}
	}()
	now := s.now()
	status := types.EvalRunSucceeded
	if runErr != "" {
		status = types.EvalRunFailed
	}
	if err := s.db.WithContext(ctx).Model(&types.EvalRun{}).Where("id = ?", run.ID).Updates(map[string]any{
		"status": status, "error": runErr, "finished": len(results),
		"summary": types.Summarize(results), "finished_at": now,
	}).Error; err != nil {
		logger.Errorf(ctx, "Eval run %s: failed to save the summary: %v", run.ID, err)
	}
}

// judgeModel is the agent's chat model, or the workspace default, or nil
// when none can be built: the run then goes on without a grade.
func (s *EvalSuiteService) judgeModel(ctx context.Context, agent *types.CustomAgent) chat.Chat {
	if s.models == nil {
		return nil
	}
	modelID := agent.Config.ModelID
	if modelID == "" {
		if all, err := s.models.ListModels(ctx); err == nil {
			if m := types.PickChatModel(all, ""); m != nil {
				modelID = m.ID
			}
		}
	}
	if modelID == "" {
		return nil
	}
	model, err := s.models.GetChatModel(ctx, modelID)
	if err != nil {
		logger.Warnf(ctx, "Eval judge model %s unavailable: %v", modelID, err)
		return nil
	}
	return model
}

// runCase asks one question in a hidden conversation of its own and scores
// the answer.
func (s *EvalSuiteService) runCase(
	ctx context.Context, run *types.EvalRun, set *types.EvalSet, agent *types.CustomAgent,
	c *types.EvalCase, judge chat.Chat,
) *types.EvalResult {
	result := &types.EvalResult{
		ID: uuid.NewString(), RunID: run.ID, CaseID: c.ID, TenantID: run.TenantID, Position: c.Position,
		Question: c.Question, Sources: types.StringArray{}, CreatedAt: s.now(),
	}
	started := time.Now()
	answer, sources, tokens, err := s.ask(ctx, set, agent, c.Question)
	result.DurationMs = time.Since(started).Milliseconds()
	result.Answer, result.Tokens = answer, tokens
	for _, src := range sources {
		result.Sources = append(result.Sources, src.Label())
	}
	if err != nil {
		result.Error = err.Error()
		return result
	}
	if len(c.ExpectedSources) > 0 {
		hit := evalsuite.SourcesHit(c.ExpectedSources, sources)
		result.SourceHit = &hit
	}
	if c.ExpectedAnswer != "" {
		coverage := evalsuite.Coverage(c.ExpectedAnswer, answer)
		result.Coverage = &coverage
		if judge != nil {
			s.grade(ctx, judge, c, result)
		}
	}
	return result
}

func (s *EvalSuiteService) grade(ctx context.Context, judge chat.Chat, c *types.EvalCase, result *types.EvalResult) {
	thinking := false
	resp, err := judge.Chat(ctx, []chat.Message{
		{Role: "user", Content: evalsuite.JudgePrompt(c.Question, c.ExpectedAnswer, result.Answer)},
	}, &chat.ChatOptions{Temperature: 0, MaxTokens: 300, Thinking: &thinking})
	if err != nil || resp == nil {
		result.JudgeReason = "the judge model did not answer"
		return
	}
	if score, reason, ok := evalsuite.ParseJudge(resp.Content); ok {
		result.JudgeScore, result.JudgeReason = &score, reason
		return
	}
	result.JudgeReason = "the judge model gave no usable grade"
}

// ask runs one question through the agent the way the chat does and returns
// the answer, the documents it retrieved and the tokens it used.
func (s *EvalSuiteService) ask(
	ctx context.Context, set *types.EvalSet, agent *types.CustomAgent, question string,
) (string, []evalsuite.Source, int, error) {
	ctx, cancel := context.WithTimeout(ctx, evalCaseTimeout)
	defer cancel()
	userID, _ := types.UserIDFromContext(ctx)
	session, err := s.sessRepo.Create(ctx, &types.Session{
		TenantID: set.TenantID, Kind: types.SessionKindEvaluation, UserID: userID,
		OwnerAuthSource: types.AuthSourceInternal, Title: "Évaluation : " + set.Name,
	})
	if err != nil {
		return "", nil, 0, fmt.Errorf("could not open the conversation: %w", err)
	}
	now := s.now()
	userMsg, err := s.messages.CreateMessage(ctx, &types.Message{
		SessionID: session.ID, Role: "user", Content: question, IsCompleted: true, CreatedAt: now,
		Channel: types.ChannelWeb,
	})
	if err != nil {
		return "", nil, 0, fmt.Errorf("could not record the question: %w", err)
	}
	answerMsg, err := s.messages.CreateMessage(ctx, &types.Message{
		SessionID: session.ID, Role: "assistant", CreatedAt: now, Channel: types.ChannelWeb,
	})
	if err != nil {
		return "", nil, 0, fmt.Errorf("could not record the answer: %w", err)
	}

	bus := event.NewEventBus()
	collected := newEvalCollector(bus)
	req := &types.QARequest{
		Session: session, Query: question, AssistantMessageID: answerMsg.ID, UserMessageID: userMsg.ID,
		CustomAgent: agent, WebSearchEnabled: agent.Config.WebSearchEnabled, Mode: types.RunModeUnattended,
	}
	if agent.IsAgentMode() {
		err = s.sessions.AgentQA(ctx, req, bus)
	} else {
		err = s.sessions.KnowledgeQA(ctx, req, bus)
	}
	answer, sources, tokens, busErr := collected.result()
	if err == nil {
		err = busErr
	}
	if err == nil && ctx.Err() != nil {
		err = fmt.Errorf("no answer after %s", evalCaseTimeout)
	}
	answerMsg.Content, answerMsg.IsCompleted, answerMsg.UpdatedAt = answer, true, s.now()
	_ = s.messages.UpdateMessage(context.WithoutCancel(ctx), answerMsg)
	return answer, sources, tokens, err
}

// evalCollector gathers what a run streams: answer chunks, the final answer
// of an agent, the retrieved documents, the token usage and any error.
type evalCollector struct {
	mu      sync.Mutex
	chunks  strings.Builder
	final   string
	sources []evalsuite.Source
	seen    map[string]bool
	tokens  int
	err     error
}

func newEvalCollector(bus *event.EventBus) *evalCollector {
	c := &evalCollector{seen: map[string]bool{}}
	bus.On(event.EventAgentFinalAnswer, func(_ context.Context, evt event.Event) error {
		if data, ok := evt.Data.(event.AgentFinalAnswerData); ok {
			c.mu.Lock()
			c.chunks.WriteString(data.Content)
			c.mu.Unlock()
		}
		return nil
	})
	bus.On(event.EventAgentReferences, func(_ context.Context, evt event.Event) error {
		if data, ok := evt.Data.(event.AgentReferencesData); ok {
			c.addSources(data.References)
		}
		return nil
	})
	bus.On(event.EventAgentComplete, func(_ context.Context, evt event.Event) error {
		data, ok := evt.Data.(event.AgentCompleteData)
		if !ok {
			return nil
		}
		c.mu.Lock()
		c.final = data.FinalAnswer
		if usage, ok := data.Usage.(*types.TokenUsage); ok && usage != nil {
			c.tokens = usage.TotalTokens
		}
		c.mu.Unlock()
		c.addSources(data.KnowledgeRefs)
		return nil
	})
	bus.On(event.EventError, func(_ context.Context, evt event.Event) error {
		if data, ok := evt.Data.(event.ErrorData); ok {
			c.mu.Lock()
			c.err = errors.New(data.Error)
			c.mu.Unlock()
		}
		return nil
	})
	return c
}

func (c *evalCollector) addSources(refs any) {
	var list []*types.SearchResult
	switch v := refs.(type) {
	case []*types.SearchResult:
		list = v
	case []interface{}:
		for _, item := range v {
			if sr, ok := item.(*types.SearchResult); ok {
				list = append(list, sr)
			}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, sr := range list {
		if sr == nil {
			continue
		}
		key := sr.KnowledgeID
		if key == "" {
			key = sr.KnowledgeTitle + "|" + sr.KnowledgeFilename
		}
		if c.seen[key] {
			continue
		}
		c.seen[key] = true
		c.sources = append(c.sources, evalsuite.Source{
			KnowledgeID: sr.KnowledgeID, Title: sr.KnowledgeTitle, Filename: sr.KnowledgeFilename,
		})
	}
}

func (c *evalCollector) result() (string, []evalsuite.Source, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	answer := c.final
	if answer == "" {
		answer = c.chunks.String()
	}
	return strings.TrimSpace(answer), append([]evalsuite.Source(nil), c.sources...), c.tokens, c.err
}

// shortID keeps an ID that fits a varchar(36) column, or nothing.
func shortID(id string) string {
	if len(id) > 36 {
		return ""
	}
	return id
}
