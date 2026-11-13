package chat

import (
	"context"
	"errors"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/api"
	"github.com/Tencent/WeKnora/internal/types"
)

type stubChat struct {
	id      string
	err     error
	chunks  []types.StreamResponse
	calls   int
	content string
}

func (s *stubChat) GetModelName() string { return s.id }
func (s *stubChat) GetModelID() string   { return s.id }
func (s *stubChat) Chat(context.Context, []Message, *ChatOptions) (*types.ChatResponse, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	return &types.ChatResponse{Content: s.content}, nil
}
func (s *stubChat) ChatStream(context.Context, []Message, *ChatOptions) (<-chan types.StreamResponse, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	ch := make(chan types.StreamResponse, len(s.chunks))
	for _, c := range s.chunks {
		ch <- c
	}
	close(ch)
	return ch, nil
}

func collect(ch <-chan types.StreamResponse) string {
	out := ""
	for r := range ch {
		out += r.Content
	}
	return out
}

func TestWithFallbackNoFallback(t *testing.T) {
	p := &stubChat{id: "a"}
	if WithFallback(p, nil) != p || WithFallback(p, &stubChat{id: "a"}) != p {
		t.Fatal("no usable fallback must return the primary itself")
	}
}

func TestFallbackChatOnQuota(t *testing.T) {
	p := &stubChat{id: "a", err: &api.HTTPError{StatusCode: 402, Body: `{"error":{"message":"Insufficient credits"}}`}}
	f := &stubChat{id: "b", content: "ok"}
	resp, err := WithFallback(p, f).Chat(context.Background(), nil, nil)
	if err != nil || resp.Content != "ok" || f.calls != 1 {
		t.Fatalf("got %v, %v, fallback calls %d", resp, err, f.calls)
	}
}

func TestFallbackChatNotOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := &stubChat{id: "a", err: context.Canceled}
	f := &stubChat{id: "b", content: "ok"}
	if _, err := WithFallback(p, f).Chat(ctx, nil, nil); !errors.Is(err, context.Canceled) || f.calls != 0 {
		t.Fatalf("cancelled call fell back: %v, calls %d", err, f.calls)
	}
}

func TestFallbackChatBothFail(t *testing.T) {
	p := &stubChat{id: "a", err: errors.New("down")}
	f := &stubChat{id: "b", err: errors.New("also down")}
	_, err := WithFallback(p, f).Chat(context.Background(), nil, nil)
	if err == nil || err.Error() != "down\nalso down" {
		t.Fatalf("want both errors, got %v", err)
	}
}

func TestFallbackStreamOnSyncError(t *testing.T) {
	p := &stubChat{id: "a", err: &api.HTTPError{StatusCode: 503}}
	f := &stubChat{id: "b", chunks: []types.StreamResponse{{Content: "secours"}}}
	ch, err := WithFallback(p, f).ChatStream(context.Background(), nil, nil)
	if err != nil || collect(ch) != "secours" {
		t.Fatalf("stream did not fall back: %v", err)
	}
}

func TestFallbackStreamOnFirstErrorChunk(t *testing.T) {
	p := &stubChat{id: "a", chunks: []types.StreamResponse{
		{ResponseType: types.ResponseTypeError, Content: "API request failed with status 429: rate limit"},
	}}
	f := &stubChat{id: "b", chunks: []types.StreamResponse{{Content: "secours"}}}
	ch, _ := WithFallback(p, f).ChatStream(context.Background(), nil, nil)
	if got := collect(ch); got != "secours" {
		t.Fatalf("got %q", got)
	}
}

func TestFallbackStreamNotAfterContent(t *testing.T) {
	p := &stubChat{id: "a", chunks: []types.StreamResponse{
		{Content: "début"},
		{ResponseType: types.ResponseTypeError, Content: "connection reset"},
	}}
	f := &stubChat{id: "b", chunks: []types.StreamResponse{{Content: "secours"}}}
	ch, _ := WithFallback(p, f).ChatStream(context.Background(), nil, nil)
	if got := collect(ch); got != "débutconnection reset" || f.calls != 0 {
		t.Fatalf("got %q, fallback calls %d", got, f.calls)
	}
}
