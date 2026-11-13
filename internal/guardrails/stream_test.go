package guardrails

import (
	"reflect"
	"testing"
)

func TestStreamWatcherFindsTermSplitAcrossChunks(t *testing.T) {
	w := NewStreamWatcher([]string{"code secret"})
	var found []string
	for _, chunk := range []string{"Voici le co", "de sec", "ret", " demandé."} {
		found = append(found, w.Feed(chunk)...)
	}
	if !reflect.DeepEqual(found, []string{"code secret"}) {
		t.Fatalf("found %v", found)
	}
}

func TestStreamWatcherWaitsForTheEndOfAWord(t *testing.T) {
	w := NewStreamWatcher([]string{"arme"})
	if got := w.Feed("Le désarme"); got != nil {
		t.Fatalf("a word still being written must wait, got %v", got)
	}
	if got := w.Feed("ment est prévu."); got != nil {
		t.Fatalf("désarmement is not the term arme, got %v", got)
	}
	if got := w.Feed(" Une arme"); got != nil {
		t.Fatalf("still waiting for the end of the word, got %v", got)
	}
	if got := w.Flush(); !reflect.DeepEqual(got, []string{"arme"}) {
		t.Fatalf("flush must check the last word, got %v", got)
	}
}

func TestStreamWatcherReportsOnceAndIgnoresAccents(t *testing.T) {
	w := NewStreamWatcher([]string{"Évasion fiscale"})
	if got := w.Feed("Parlons d'EVASION fiscale. "); !reflect.DeepEqual(got, []string{"Évasion fiscale"}) {
		t.Fatalf("got %v", got)
	}
	if got := w.Feed("Encore l'évasion fiscale. "); got != nil {
		t.Fatalf("a term is reported once, got %v", got)
	}
}

func TestStreamWatcherWindowDoesNotStartInsideAWord(t *testing.T) {
	w := NewStreamWatcher([]string{"arme"})
	long := ""
	for len(long) < 300 {
		long += "x "
	}
	// After trimming, the window must not begin with the tail "arme" of
	// "désarme".
	if got := w.Feed("désarme " + long); got != nil {
		t.Fatalf("got %v", got)
	}
}

func TestNewStreamWatcherWithoutTerms(t *testing.T) {
	if NewStreamWatcher(nil) != nil {
		t.Fatal("no terms, no watcher")
	}
	var w *StreamWatcher
	if w.Feed("x") != nil || w.Flush() != nil {
		t.Fatal("a nil watcher finds nothing")
	}
}
