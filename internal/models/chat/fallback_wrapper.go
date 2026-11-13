package chat

import (
	"context"
	"errors"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/failover"
	"github.com/Tencent/WeKnora/internal/types"
)

// fallbackChat sends a call to the fallback model when the primary model
// fails before answering: out of credit, key refused, rate limited, provider
// down. The idea and the rule (fall back on every failure of a chain the
// administrator named, except a caller who gave up) come from Bifrost; see
// internal/models/failover.
//
// A stream falls back only while nothing has reached the caller yet: once the
// primary has sent text, switching models would splice two answers together.
type fallbackChat struct {
	primary  Chat
	fallback Chat
}

// WithFallback returns primary, falling back to fallback. A nil fallback, or
// one that is the primary itself, returns primary unchanged.
func WithFallback(primary, fallback Chat) Chat {
	if primary == nil || fallback == nil || fallback.GetModelID() == primary.GetModelID() {
		return primary
	}
	return &fallbackChat{primary: primary, fallback: fallback}
}

func (f *fallbackChat) GetModelName() string { return f.primary.GetModelName() }
func (f *fallbackChat) GetModelID() string   { return f.primary.GetModelID() }

// FallbackModelID is the id of the model that takes over on failure.
func (f *fallbackChat) FallbackModelID() string { return f.fallback.GetModelID() }

func (f *fallbackChat) Chat(ctx context.Context, messages []Message, opts *ChatOptions) (*types.ChatResponse, error) {
	resp, err := f.primary.Chat(ctx, messages, opts)
	if err == nil || ctx.Err() != nil || !failover.ShouldFallback(err) {
		return resp, err
	}
	f.logSwitch(ctx, err)
	resp, fbErr := f.fallback.Chat(ctx, messages, opts)
	if fbErr != nil {
		return nil, errors.Join(err, fbErr)
	}
	return resp, nil
}

func (f *fallbackChat) ChatStream(
	ctx context.Context, messages []Message, opts *ChatOptions,
) (<-chan types.StreamResponse, error) {
	ch, err := f.primary.ChatStream(ctx, messages, opts)
	if err != nil {
		if ctx.Err() != nil || !failover.ShouldFallback(err) {
			return ch, err
		}
		f.logSwitch(ctx, err)
		fb, fbErr := f.fallback.ChatStream(ctx, messages, opts)
		if fbErr != nil {
			return nil, errors.Join(err, fbErr)
		}
		return fb, nil
	}
	if ch == nil {
		return nil, nil
	}
	out := make(chan types.StreamResponse)
	go f.pump(ctx, messages, opts, ch, out)
	return out, nil
}

// pump forwards the primary stream. An error chunk that arrives before
// anything was forwarded starts the fallback stream instead.
func (f *fallbackChat) pump(
	ctx context.Context, messages []Message, opts *ChatOptions,
	ch <-chan types.StreamResponse, out chan<- types.StreamResponse,
) {
	defer close(out)
	forwarded := false
	for resp := range ch {
		if !forwarded && resp.ResponseType == types.ResponseTypeError && ctx.Err() == nil {
			primaryErr := errors.New(resp.Content)
			if failover.ShouldFallback(primaryErr) {
				fb, fbErr := f.fallback.ChatStream(ctx, messages, opts)
				if fbErr == nil && fb != nil {
					f.logSwitch(ctx, primaryErr)
					go drain(ch)
					forward(ctx, fb, out)
					return
				}
				logger.Warnf(ctx, "[Fallback] fallback model %s failed too: %v", f.fallback.GetModelID(), fbErr)
			}
		}
		select {
		case out <- resp:
			forwarded = true
		case <-ctx.Done():
			go drain(ch)
			return
		}
	}
}

func (f *fallbackChat) logSwitch(ctx context.Context, err error) {
	logger.Warnf(ctx, "[Fallback] model %s (%s) failed (%s), switching to %s (%s): %v",
		f.primary.GetModelID(), f.primary.GetModelName(), failover.Classify(err),
		f.fallback.GetModelID(), f.fallback.GetModelName(), err)
}

func forward(ctx context.Context, in <-chan types.StreamResponse, out chan<- types.StreamResponse) {
	for resp := range in {
		select {
		case out <- resp:
		case <-ctx.Done():
			go drain(in)
			return
		}
	}
}

func drain(ch <-chan types.StreamResponse) {
	for range ch {
	}
}
