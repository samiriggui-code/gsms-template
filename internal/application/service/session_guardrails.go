package service

import (
	"context"
	"encoding/json"
	"strings"
	"sync"

	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/guardrails"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

// guardQuestion runs the workspace guardrails on a question before
// KnowledgeQA or AgentQA does anything with it, which covers every channel:
// web chat, agents, embed, API, IM and automations. In block mode it masks
// personal data in req.Query and, when the question is refused, streams the
// refusal as the answer and returns true: the caller must then stop. It also
// starts watching the answer for a copy of the agent's system prompt.
// logQuery is the question as it may appear in server logs.
func (s *sessionService) guardQuestion(
	ctx context.Context, req *types.QARequest, eventBus *event.EventBus, agentMode bool,
) (refused bool, logQuery string) {
	if req == nil {
		return false, ""
	}
	logQuery = req.Query
	if req.Session == nil || req.Resume != nil {
		return false, logQuery
	}
	cfg := s.workspaceGuardrails(ctx, req.Session.TenantID)
	if cfg.Mode != types.GuardrailsModeOff && cfg.MaskPersonalData {
		logQuery, _ = guardrails.MaskPersonalData(req.Query)
	}
	// The monthly budget is checked first and whatever the guardrails mode:
	// a refused question costs nothing.
	if s.guardBudget(ctx, req, eventBus, agentMode) {
		return true, logQuery
	}
	if cfg.Mode == types.GuardrailsModeOff {
		return false, logQuery
	}
	if cfg.DetectPromptLeak && eventBus != nil && req.CustomAgent != nil {
		s.watchPromptLeak(ctx, req, eventBus, req.CustomAgent.Config.SystemPrompt)
	}

	result := guardrails.CheckInput(cfg, req.Query)
	if len(result.Findings) == 0 {
		s.watchAnswerTerms(ctx, req, eventBus, cfg)
		return false, logQuery
	}
	refused = cfg.Mode == types.GuardrailsModeBlock && result.Blocking()
	s.recordGuardrails(ctx, req, result.Findings, req.Query, refused)
	logger.Infof(ctx, "Guardrails fired on session %s: %v (refused=%v)",
		req.Session.ID, guardrails.Kinds(result.Findings), refused)

	if cfg.Mode == types.GuardrailsModeBlock {
		req.Query = result.Masked
	}
	if !refused {
		s.watchAnswerTerms(ctx, req, eventBus, cfg)
	}
	if refused {
		message := cfg.BlockedMessage
		if message == "" {
			message = guardrails.DefaultBlockedMessage
		}
		s.emitRefusal(ctx, req, eventBus, message, agentMode)
	}
	return refused, logQuery
}

// workspaceGuardrails is the guardrails setting of the workspace that owns
// the conversation. A lookup failure falls back to the default, which only
// records.
func (s *sessionService) workspaceGuardrails(ctx context.Context, tenantID uint64) types.GuardrailsConfig {
	if tenant, ok := types.TenantInfoFromContext(ctx); ok && tenant != nil && tenant.ID == tenantID {
		return tenant.EffectiveGuardrails()
	}
	if s.tenantService == nil || tenantID == 0 {
		return types.DefaultGuardrailsConfig()
	}
	tenant, err := s.tenantService.GetTenantByID(ctx, tenantID)
	if err != nil {
		logger.Warnf(ctx, "Guardrails: workspace %d not loaded, using the default setting: %v", tenantID, err)
		return types.DefaultGuardrailsConfig()
	}
	return tenant.EffectiveGuardrails()
}

// emitRefusal streams the refusal the way a model answer ends, so every
// caller (web stream, IM, embed, automations) completes the turn as usual.
func (s *sessionService) emitRefusal(
	ctx context.Context, req *types.QARequest, eventBus *event.EventBus, message string, agentMode bool,
) {
	if eventBus == nil {
		return
	}
	if err := eventBus.Emit(ctx, event.Event{
		ID:        generateEventID("guardrails"),
		Type:      event.EventAgentFinalAnswer,
		SessionID: req.Session.ID,
		Data:      event.AgentFinalAnswerData{Content: message, Done: true},
	}); err != nil {
		logger.Errorf(ctx, "Guardrails: failed to emit the refusal: %v", err)
	}
	if !agentMode {
		return
	}
	if err := eventBus.Emit(ctx, event.Event{
		ID:        generateEventID("complete"),
		Type:      event.EventAgentComplete,
		SessionID: req.Session.ID,
		Data: event.AgentCompleteData{
			SessionID:   req.Session.ID,
			FinalAnswer: message,
			MessageID:   req.AssistantMessageID,
		},
	}); err != nil {
		logger.Errorf(ctx, "Guardrails: failed to emit the completion: %v", err)
	}
}

// watchPromptLeak collects the streamed answer and, once it is complete,
// records an incident when it copies the agent's system prompt. It only
// records: the answer has already reached the user.
func (s *sessionService) watchPromptLeak(
	ctx context.Context, req *types.QARequest, eventBus *event.EventBus, systemPrompt string,
) {
	if strings.TrimSpace(systemPrompt) == "" {
		return
	}
	var (
		mu      sync.Mutex
		answer  strings.Builder
		checked bool
	)
	check := func(full string) {
		mu.Lock()
		if checked {
			mu.Unlock()
			return
		}
		checked = true
		if full == "" {
			full = answer.String()
		}
		mu.Unlock()
		if !guardrails.LeaksSystemPrompt(systemPrompt, full) {
			return
		}
		s.recordGuardrails(context.WithoutCancel(ctx), req,
			[]guardrails.Finding{{Kind: guardrails.KindPromptLeak, Detail: "system_prompt"}}, full, false)
	}
	eventBus.On(event.EventAgentFinalAnswer, func(_ context.Context, evt event.Event) error {
		data, ok := evt.Data.(event.AgentFinalAnswerData)
		if !ok {
			return nil
		}
		mu.Lock()
		answer.WriteString(data.Content)
		mu.Unlock()
		if data.Done {
			check("")
		}
		return nil
	})
	eventBus.On(event.EventAgentComplete, func(_ context.Context, evt event.Event) error {
		data, ok := evt.Data.(event.AgentCompleteData)
		if !ok || data.Suspended != nil {
			return nil
		}
		check(data.FinalAnswer)
		return nil
	})
}

// recordGuardrails writes one audit entry for the checks that fired. The
// excerpt has personal data masked; the entry never holds the full text.
func (s *sessionService) recordGuardrails(
	ctx context.Context, req *types.QARequest, findings []guardrails.Finding, text string, refused bool,
) {
	if s.auditLog == nil {
		return
	}
	details, err := json.Marshal(map[string]interface{}{
		"kinds":    guardrails.Kinds(findings),
		"findings": findings,
		"channel":  req.Session.OwnerAuthSource,
		"agent_id": agentIDOf(req),
		"excerpt":  guardrails.Excerpt(text),
	})
	if err != nil {
		return
	}
	outcome := types.AuditOutcomeSuccess
	if refused {
		outcome = types.AuditOutcomeDenied
	}
	actor := types.SessionOwnerIDFromContext(ctx)
	if len(actor) > 36 {
		actor = ""
	}
	_ = s.auditLog.Log(ctx, &types.AuditLog{
		TenantID:    req.Session.TenantID,
		ActorUserID: actor,
		Action:      types.AuditActionGuardrailsTriggered,
		ScopeType:   "session",
		ScopeID:     req.Session.ID,
		TargetType:  "message",
		TargetID:    req.UserMessageID,
		Outcome:     outcome,
		Details:     types.JSON(details),
	})
}

func agentIDOf(req *types.QARequest) string {
	if req.CustomAgent == nil {
		return ""
	}
	return req.CustomAgent.ID
}
