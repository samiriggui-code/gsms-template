package memory

// Shared memory scopes: notes that serve a whole workspace (team) or everyone
// talking to one agent, next to each user's personal memory. A shared scope is
// stored as its own memory subject ("scope_workspace:<tenant>",
// "scope_agent:<agent id>") inside the caller's tenant, so every per-subject
// guarantee of the personal path — locking, dedupe, tombstones, capacity,
// vectors — applies unchanged and no scope can reach another tenant.

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// ErrSharedScopeDisabled is returned when a shared scope is off for the workspace.
var ErrSharedScopeDisabled = errors.New("memory: shared scope is disabled")

// ErrInvalidSharedScope is returned for an unknown scope or a missing reference.
var ErrInvalidSharedScope = errors.New("memory: invalid shared scope")

// callerTenant is the tenant shared scopes live in: the caller's, like personal memory.
func callerTenant(ctx context.Context) (uint64, error) {
	if tenantID := types.CallerFromContext(ctx).TenantID; tenantID != 0 {
		return tenantID, nil
	}
	if tenantID, ok := types.TenantIDFromContext(ctx); ok && tenantID != 0 {
		return tenantID, nil
	}
	return 0, ErrNoMemoryScope
}

// sharedScope builds the memory subject of a shared scope. The workspace
// scope's reference is always the tenant itself.
func sharedScope(tenantID uint64, scopeType, ref string) (interfaces.MemoryScope, error) {
	switch scopeType {
	case types.MemoryScopeWorkspace:
		ref = strconv.FormatUint(tenantID, 10)
	case types.MemoryScopeAgent:
		ref = strings.TrimSpace(ref)
		if ref == "" {
			return interfaces.MemoryScope{}, ErrInvalidSharedScope
		}
	default:
		return interfaces.MemoryScope{}, ErrInvalidSharedScope
	}
	return interfaces.MemoryScope{TenantID: tenantID, SubjectID: types.SharedMemorySubjectID(scopeType, ref)}, nil
}

// scopeConfig is cfg with the shared scope's capacity, so the common write
// path enforces the scope's own cap.
func scopeConfig(cfg *types.MemoryConfig, policy types.MemoryScopePolicy) *types.MemoryConfig {
	scoped := *cfg
	scoped.MaxItems = policy.MaxItems
	return &scoped
}

type sharedTarget struct {
	scopeType string
	scope     interfaces.MemoryScope
	policy    types.MemoryScopePolicy
}

// activeSharedTargets lists the shared scopes this request reads and writes:
// the workspace scope, and the agent scope when an agent is answering.
func (s *Service) activeSharedTargets(ctx context.Context) ([]sharedTarget, *types.MemoryConfig) {
	if !types.MemoryAllowedForAgent(ctx) {
		return nil, nil
	}
	tenantID, err := callerTenant(ctx)
	if err != nil {
		return nil, nil
	}
	cfg := s.workspaceConfig(ctx, tenantID)
	var targets []sharedTarget
	for _, scopeType := range types.SharedMemoryScopes {
		if !cfg.SharedScopeEnabled(scopeType) {
			continue
		}
		ref := ""
		if scopeType == types.MemoryScopeAgent {
			ref = types.MemoryAgentIDFromContext(ctx)
			if ref == "" {
				continue
			}
		}
		scope, err := sharedScope(tenantID, scopeType, ref)
		if err != nil {
			continue
		}
		targets = append(targets, sharedTarget{scopeType: scopeType, scope: scope, policy: cfg.ScopePolicy(scopeType)})
	}
	return targets, cfg
}

// recallShared assembles the shared notes for one turn, each scope with its
// own envelope and budget. Like personal recall it never fails a request.
func (s *Service) recallShared(ctx context.Context, query string) interfaces.MemoryRecall {
	targets, cfg := s.activeSharedTargets(ctx)
	var out interfaces.MemoryRecall
	for _, t := range targets {
		prompt, items := s.recallScope(ctx, t, cfg, query)
		out.Prompt += prompt
		out.Items = append(out.Items, items...)
	}
	return out
}

func (s *Service) recallScope(
	ctx context.Context, t sharedTarget, cfg *types.MemoryConfig, query string,
) (string, []*types.MemoryItem) {
	resident, err := s.repo.ListActiveResident(ctx, t.scope, 60)
	if err != nil {
		logger.Warnf(ctx, "memory: load shared %s resident items failed: %v", t.scopeType, err)
		resident = nil
	}
	block := types.RenderMemoryBlock(resident)

	situational, err := s.repo.ListActiveByKinds(ctx, t.scope,
		[]string{types.MemoryKindFact, types.MemoryKindTask}, lexicalPoolSize(cfg))
	if err != nil {
		logger.Warnf(ctx, "memory: load shared %s items failed: %v", t.scopeType, err)
		situational = nil
	}
	seen := make(map[string]struct{}, len(resident))
	for _, item := range resident {
		seen[item.ID] = struct{}{}
	}
	candidates := situational[:0:0]
	for _, item := range situational {
		if _, ok := seen[item.ID]; !ok {
			candidates = append(candidates, item)
		}
	}
	matched, _ := s.selectRecallWithTrace(ctx, t.scope, cfg, recallSelection{
		Query:      query,
		Candidates: candidates,
		Kinds:      []string{types.MemoryKindFact, types.MemoryKindTask},
		ExcludeIDs: seen,
		MaxItems:   t.policy.RecallMaxItems,
		RuneBudget: t.policy.RecallRuneBudget,
	})
	prompt := types.WrapSharedMemoryForPrompt(t.scopeType, block, types.RenderMemoryRecall(matched))
	if prompt == "" {
		return "", nil
	}
	used := append(residentItemsWithinBlock(resident, block), matched...)
	s.touchAsync(ctx, t.scope, used)
	logger.Infof(ctx, "memory: shared recall scope=%s resident=%d matched=%d", t.scopeType, len(resident), len(matched))
	return prompt, used
}

// RememberShared stores a statement a user explicitly asked to share with the
// team or the agent. It is held for approval when the scope requires it.
func (s *Service) RememberShared(
	ctx context.Context, scopeType string, item types.MemoryItem,
) (*types.MemoryItem, error) {
	targets, cfg := s.activeSharedTargets(ctx)
	for _, t := range targets {
		if t.scopeType != scopeType {
			continue
		}
		item.ForcePending = t.policy.RequireApproval
		return s.write(ctx, t.scope, scopeConfig(cfg, t.policy), item)
	}
	return nil, ErrSharedScopeDisabled
}

// resolveShared authorizes an admin request against the caller's tenant.
func (s *Service) resolveShared(
	ctx context.Context, req types.SharedMemoryScopeRef,
) (interfaces.MemoryScope, *types.MemoryConfig, types.MemoryScopePolicy, error) {
	tenantID, err := callerTenant(ctx)
	if err != nil {
		return interfaces.MemoryScope{}, nil, types.MemoryScopePolicy{}, err
	}
	scope, err := sharedScope(tenantID, req.Scope, req.Ref)
	if err != nil {
		return interfaces.MemoryScope{}, nil, types.MemoryScopePolicy{}, err
	}
	cfg := s.workspaceConfig(ctx, tenantID)
	policy := cfg.ScopePolicy(req.Scope)
	return scope, scopeConfig(cfg, policy), policy, nil
}

// ListSharedItems lists one shared scope for the admin manager.
func (s *Service) ListSharedItems(
	ctx context.Context, req types.SharedMemoryScopeRef, status string, limit, offset int,
) ([]*types.MemoryItem, int64, error) {
	scope, _, _, err := s.resolveShared(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.ListItems(ctx, scope, status, limit, offset)
}

// CreateSharedItem adds a note written by an admin. It takes effect at once —
// the admin is the approver — and, like an explicit "remember this", is
// injected on every turn rather than only when a question matches it: a
// shared note an admin bothered to write is a standing rule.
func (s *Service) CreateSharedItem(
	ctx context.Context, req types.SharedMemoryScopeRef, kind, content string, importance int,
) (*types.MemoryItem, error) {
	scope, cfg, policy, err := s.resolveShared(ctx, req)
	if err != nil {
		return nil, err
	}
	if !cfg.MemoryEnabled() || !policy.Enabled() {
		return nil, ErrSharedScopeDisabled
	}
	if !types.IsValidMemoryKind(kind) {
		kind = types.MemoryKindFact
	}
	if importance <= 0 {
		importance = 3
	}
	return s.write(ctx, scope, cfg, types.MemoryItem{
		Kind: kind, Content: content, Importance: importance, Origin: types.MemoryOriginExplicit,
	})
}

// UpdateSharedItem edits one shared note.
func (s *Service) UpdateSharedItem(
	ctx context.Context, req types.SharedMemoryScopeRef, id, content string, importance int,
) (*types.MemoryItem, error) {
	scope, _, _, err := s.resolveShared(ctx, req)
	if err != nil {
		return nil, err
	}
	return s.updateItemIn(ctx, scope, id, content, importance)
}

// DeleteSharedItem forgets one shared note and stops it from being proposed again.
func (s *Service) DeleteSharedItem(ctx context.Context, req types.SharedMemoryScopeRef, id string) error {
	scope, _, _, err := s.resolveShared(ctx, req)
	if err != nil {
		return err
	}
	return s.deleteItemIn(ctx, scope, id)
}

// ConfirmSharedItem approves a pending shared note.
func (s *Service) ConfirmSharedItem(
	ctx context.Context, req types.SharedMemoryScopeRef, id string,
) (*types.MemoryItem, error) {
	scope, cfg, _, err := s.resolveShared(ctx, req)
	if err != nil {
		return nil, err
	}
	return s.confirmItemIn(ctx, scope, cfg, id)
}

// RejectSharedItem declines a pending shared note; the tombstone keeps it from coming back.
func (s *Service) RejectSharedItem(ctx context.Context, req types.SharedMemoryScopeRef, id string) error {
	return s.DeleteSharedItem(ctx, req, id)
}
