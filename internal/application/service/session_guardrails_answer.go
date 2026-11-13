package service

import (
	"context"
	"strings"
	"sync"

	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/guardrails"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

// watchAnswerTerms checks the streamed answer for the workspace blocked
// terms, as Wanwu does with its sensitive-word lists (see
// guardrails.StreamWatcher). In log mode it records the first time terms
// show up. In block mode it also retracts the answer segment that holds them,
// replacing it with the refusal message, and drops the rest of the answer:
// every channel then stores and shows the refusal instead.
func (s *sessionService) watchAnswerTerms(
	ctx context.Context, req *types.QARequest, eventBus *event.EventBus, cfg types.GuardrailsConfig,
) {
	watcher := guardrails.NewStreamWatcher(cfg.BlockedTerms)
	if watcher == nil || eventBus == nil {
		return
	}
	block := cfg.Mode == types.GuardrailsModeBlock
	message := cfg.BlockedMessage
	if message == "" {
		message = guardrails.DefaultBlockedMessage
	}
	var (
		mu       sync.Mutex
		answer   strings.Builder
		recorded bool
		cut      bool
	)
	record := func(terms []string) {
		if recorded {
			return
		}
		recorded = true
		findings := make([]guardrails.Finding, 0, len(terms))
		for _, term := range terms {
			findings = append(findings, guardrails.Finding{Kind: guardrails.KindBlockedTerm, Detail: term})
		}
		s.recordGuardrails(context.WithoutCancel(ctx), req, findings, answer.String(), block)
		logger.Infof(ctx, "Guardrails: blocked term in the answer of session %s (refused=%v)", req.Session.ID, block)
	}

	eventBus.Intercept(event.EventAgentFinalAnswer, func(_ context.Context, evt event.Event) []event.Event {
		data, ok := finalAnswerData(evt)
		if !ok {
			return []event.Event{evt}
		}
		mu.Lock()
		defer mu.Unlock()
		if cut {
			return nil
		}
		answer.WriteString(data.Content)
		terms := watcher.Feed(data.Content)
		if data.Done {
			terms = append(terms, watcher.Flush()...)
		}
		if len(terms) == 0 {
			return []event.Event{evt}
		}
		record(terms)
		if !block {
			return []event.Event{evt}
		}
		cut = true
		evt.Data = event.AgentFinalAnswerData{Replace: true, Content: message, Done: true}
		return []event.Event{evt}
	})
	eventBus.Intercept(event.EventAgentComplete, func(_ context.Context, evt event.Event) []event.Event {
		data, ok := evt.Data.(event.AgentCompleteData)
		if !ok {
			return []event.Event{evt}
		}
		mu.Lock()
		defer mu.Unlock()
		if !cut && data.Suspended == nil {
			// An answer that never streamed (or whose last word ended it).
			if terms := watcher.Flush(); len(terms) > 0 {
				record(terms)
				cut = block
			}
		}
		if cut {
			data.FinalAnswer = message
			evt.Data = data
		}
		return []event.Event{evt}
	})
}

func finalAnswerData(evt event.Event) (event.AgentFinalAnswerData, bool) {
	switch d := evt.Data.(type) {
	case event.AgentFinalAnswerData:
		return d, true
	case *event.AgentFinalAnswerData:
		if d != nil {
			return *d, true
		}
	}
	return event.AgentFinalAnswerData{}, false
}
