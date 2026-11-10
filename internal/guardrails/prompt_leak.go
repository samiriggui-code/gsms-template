package guardrails

import (
	"regexp"
	"strings"
)

// minLeakSentenceRunes is the shortest sentence of a system prompt that
// counts: shorter ones ("Réponds en français.") show up in honest answers.
const minLeakSentenceRunes = 40

var sentenceEnd = regexp.MustCompile(`[.!?;:\n]+`)

// LeaksSystemPrompt reports whether answer copies the system prompt: two of
// its sentences of 40 characters or more, or its only one, found word for
// word (case, accents and punctuation aside).
func LeaksSystemPrompt(systemPrompt, answer string) bool {
	if strings.TrimSpace(systemPrompt) == "" || strings.TrimSpace(answer) == "" {
		return false
	}
	haystack := " " + fold(answer) + " "
	var sentences []string
	for _, part := range sentenceEnd.Split(systemPrompt, -1) {
		folded := fold(part)
		if len([]rune(folded)) >= minLeakSentenceRunes {
			sentences = append(sentences, folded)
		}
	}
	if len(sentences) == 0 {
		return false
	}
	need := 2
	if len(sentences) == 1 {
		need = 1
	}
	found := 0
	for _, sentence := range sentences {
		if strings.Contains(haystack, " "+sentence+" ") {
			found++
			if found >= need {
				return true
			}
		}
	}
	return false
}
