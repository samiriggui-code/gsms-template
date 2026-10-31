package memory

// Automatic proposals for shared scopes. When a workspace sets a shared scope
// to "auto", the existing extraction call is told it may mark a note as
// belonging to the team or to the agent. Nothing changes for workspaces that
// keep shared scopes off: the prompt and schema sent are exactly the personal ones.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

// shareTeam and shareAgent are the values the model writes in "share".
const (
	shareTeam  = "team"
	shareAgent = "agent"
)

var shareToScope = map[string]string{
	shareTeam:  types.MemoryScopeWorkspace,
	shareAgent: types.MemoryScopeAgent,
}

// autoSharedTargets returns the shared scopes extraction may write to for this
// request, keyed by scope type.
func (s *Service) autoSharedTargets(ctx context.Context) map[string]sharedTarget {
	targets, _ := s.activeSharedTargets(ctx)
	out := make(map[string]sharedTarget, len(targets))
	for _, t := range targets {
		if t.policy.AutoExtract() {
			out[t.scopeType] = t
		}
	}
	return out
}

// sharedExtractionSection is appended to the system prompt when at least one
// shared scope accepts automatic proposals.
func sharedExtractionSection(targets map[string]sharedTarget) string {
	var options []string
	if _, ok := targets[types.MemoryScopeWorkspace]; ok {
		options = append(options, `"team" for knowledge that serves the whole team or organization: `+
			`decisions, conventions, customer or project context, how things are done here`)
	}
	if _, ok := targets[types.MemoryScopeAgent]; ok {
		options = append(options, `"agent" for knowledge about how this assistant should handle its domain, `+
			`useful whoever asks`)
	}
	return `

Shared notes
- Besides notes about this user, you may propose shared notes. Add "share" to a memory:
  ` + strings.Join(options, "\n  ") + `.
- Leave "share" null for anything personal: who the user is, their preferences, their own tasks.
- Shared notes are always "add" with "target" null. Never put credentials or personal data in them.
- Only share durable, reusable facts stated in the conversation; when unsure, do not share.`
}

// extractionRequestFor returns the system prompt and schema for a run.
func extractionRequestFor(targets map[string]sharedTarget) (string, json.RawMessage) {
	if len(targets) == 0 {
		return extractionSystemPrompt, extractionSchema
	}
	enum := []any{nil}
	if _, ok := targets[types.MemoryScopeWorkspace]; ok {
		enum = append(enum, shareTeam)
	}
	if _, ok := targets[types.MemoryScopeAgent]; ok {
		enum = append(enum, shareAgent)
	}
	var schema map[string]any
	if err := json.Unmarshal(extractionSchema, &schema); err != nil {
		return extractionSystemPrompt, extractionSchema
	}
	memories, _ := schema["properties"].(map[string]any)["memories"].(map[string]any)
	items, _ := memories["items"].(map[string]any)
	props, _ := items["properties"].(map[string]any)
	if props == nil {
		return extractionSystemPrompt, extractionSchema
	}
	props["share"] = map[string]any{"type": []string{"string", "null"}, "enum": enum}
	raw, err := json.Marshal(schema)
	if err != nil {
		return extractionSystemPrompt, extractionSchema
	}
	return extractionSystemPrompt + sharedExtractionSection(targets), raw
}

// isSkippableWriteError reports refusals that must not fail an extraction run.
func isSkippableWriteError(err error) bool {
	return errors.Is(err, ErrPreviouslyForgotten) || errors.Is(err, ErrSensitiveContent) ||
		errors.Is(err, types.ErrMemoryConflict)
}

// applySharedDecision writes one proposed shared note. It reports whether a
// note was stored; a refusal (sensitive, forgotten, conflict) is not an error.
func (s *Service) applySharedDecision(
	ctx context.Context,
	t sharedTarget,
	cfg *types.MemoryConfig,
	segment transcriptSegment,
	decision extractionDecision,
) (bool, error) {
	if types.SanitizeMemoryContent(decision.Content) == "" {
		return false, nil
	}
	kind := decision.Kind
	if kind == types.MemoryKindProfile || !types.IsValidMemoryKind(kind) {
		// A shared note is never a profile of the person speaking.
		kind = types.MemoryKindFact
	}
	source := decision.resolveSource(segment)
	item := types.MemoryItem{
		Kind:            kind,
		Content:         decision.Content,
		Topic:           types.SanitizeMemoryTopic(decision.Topic),
		Importance:      decision.Importance,
		Origin:          types.MemoryOriginExtracted,
		SourceSessionID: source.sessionID,
		SourceMessageID: source.messageID,
		ExpiresAt:       parseExpiry(decision.ExpiresAt),
		Inferred:        decision.Inferred,
		ForcePending:    t.policy.RequireApproval,
	}
	if _, err := s.write(ctx, t.scope, scopeConfig(cfg, t.policy), item); err != nil {
		if isSkippableWriteError(err) {
			return false, nil
		}
		return false, err
	}
	logger.Infof(ctx, "memory: proposed a shared note in scope %s", t.scopeType)
	return true, nil
}
