// The sliding-window check of a streamed answer is adapted from Wanwu
// (internal/bff-service/service/sensitive_check.go, commit b0f7098),
// https://github.com/UnicomAI/wanwu, Copyright 2025 China Unicom Data
// Intelligence Co., Ltd, licensed under the Apache License, Version 2.0.
// See THIRD_PARTY_NOTICES.md.
//
// Changes for GsKnora: the window holds the last characters of the answer
// rather than the last 20 chunks, so a term split over many one-character
// chunks is still caught; the terms are the workspace blocked terms matched
// by MatchBlockedTerms (whole words, no case, no accents) instead of an
// Aho-Corasick dictionary; the watcher only decides, and the caller replaces
// the answer.

package guardrails

import (
	"unicode"
	"unicode/utf8"
)

// streamWindowFloor is the least number of characters the window keeps.
const streamWindowFloor = 256

// StreamWatcher looks for blocked terms in an answer as it streams. Each
// chunk is checked together with the end of the text before it, so a term
// split across chunks is found as soon as its last letter arrives.
type StreamWatcher struct {
	terms  []string
	window []byte
	keep   int
	found  []string
}

// NewStreamWatcher returns a watcher for terms, or nil when there are none.
func NewStreamWatcher(terms []string) *StreamWatcher {
	if len(terms) == 0 {
		return nil
	}
	longest := 0
	for _, term := range terms {
		if n := utf8.RuneCountInString(term); n > longest {
			longest = n
		}
	}
	keep := 2 * longest
	if keep < streamWindowFloor {
		keep = streamWindowFloor
	}
	return &StreamWatcher{terms: terms, keep: keep}
}

// Feed adds a chunk and returns the terms found for the first time. Terms
// match whole words, so the word still being written at the end of the
// window waits for the next chunk (or Flush) before it is checked.
func (w *StreamWatcher) Feed(chunk string) []string {
	if w == nil || chunk == "" {
		return nil
	}
	w.window = append(w.window, chunk...)
	if extra := utf8.RuneCount(w.window) - w.keep; extra > 0 {
		cut := 0
		for i := 0; i < extra; i++ {
			_, size := utf8.DecodeRune(w.window[cut:])
			cut += size
		}
		// Never start the window inside a word: "désarmé" cut to "armé"
		// would match a term it does not contain.
		for cut < len(w.window) {
			r, size := utf8.DecodeRune(w.window[cut:])
			if !isWordRune(r) {
				break
			}
			cut += size
		}
		w.window = append([]byte(nil), w.window[cut:]...)
	}
	end := len(w.window)
	for end > 0 {
		r, size := utf8.DecodeLastRune(w.window[:end])
		if !isWordRune(r) {
			break
		}
		end -= size
	}
	return w.check(string(w.window[:end]))
}

// Flush checks the whole window, last word included, once the answer ends.
func (w *StreamWatcher) Flush() []string {
	if w == nil {
		return nil
	}
	return w.check(string(w.window))
}

func (w *StreamWatcher) check(text string) []string {
	var fresh []string
	for _, term := range MatchBlockedTerms(w.terms, text) {
		if !contains(w.found, term) {
			w.found = append(w.found, term)
			fresh = append(fresh, term)
		}
	}
	return fresh
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
