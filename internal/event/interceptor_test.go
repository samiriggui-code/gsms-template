package event

import (
	"context"
	"testing"
)

func TestInterceptRewritesDropsAndSplits(t *testing.T) {
	bus := NewEventBus()
	var got []string
	bus.On(EventAgentFinalAnswer, func(_ context.Context, evt Event) error {
		got = append(got, evt.Data.(AgentFinalAnswerData).Content)
		return nil
	})
	bus.Intercept(EventAgentFinalAnswer, func(_ context.Context, evt Event) []Event {
		switch evt.Data.(AgentFinalAnswerData).Content {
		case "drop":
			return nil
		case "split":
			a, b := evt, evt
			a.Data = AgentFinalAnswerData{Content: "s1"}
			b.Data = AgentFinalAnswerData{Content: "s2"}
			return []Event{a, b}
		}
		evt.Data = AgentFinalAnswerData{Content: evt.Data.(AgentFinalAnswerData).Content + "!"}
		return []Event{evt}
	})
	for _, c := range []string{"a", "drop", "split"} {
		if err := bus.Emit(context.Background(), Event{Type: EventAgentFinalAnswer, Data: AgentFinalAnswerData{Content: c}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := bus.EmitAndWait(context.Background(), Event{Type: EventAgentFinalAnswer, Data: AgentFinalAnswerData{Content: "w"}}); err != nil {
		t.Fatal(err)
	}
	want := []string{"a!", "s1", "s2", "w!"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
