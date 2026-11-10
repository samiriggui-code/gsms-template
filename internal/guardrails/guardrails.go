// Package guardrails holds the workspace checks run on every question and
// answer: attempts to override the instructions, blocked terms, personal data
// and copies of the system prompt. The checks are local rules: they call no
// model and cost nothing per question.
package guardrails

import (
	"strings"
	"unicode"

	"github.com/Tencent/WeKnora/internal/types"
)

// Kind names one family of checks.
type Kind string

// The families of checks, as recorded in the audit details.
const (
	KindInjection    Kind = "injection"
	KindBlockedTerm  Kind = "blocked_term"
	KindPersonalData Kind = "personal_data"
	KindPromptLeak   Kind = "prompt_leak"
)

// DefaultBlockedMessage answers a refused question when the workspace wrote
// no message of its own.
const DefaultBlockedMessage = "Je ne peux pas répondre à cette demande. " +
	"Reformulez votre question ou contactez l'administrateur de l'espace."

// excerptRunes bounds the excerpt kept in the audit log.
const excerptRunes = 160

// Finding is one check that fired. Detail names the rule, the term or the
// kind of personal data; it never holds the personal data itself.
type Finding struct {
	Kind   Kind   `json:"kind"`
	Detail string `json:"detail"`
}

// InputResult is the outcome of the checks on a question.
type InputResult struct {
	Findings []Finding
	// Masked is the question with personal data masked, or the question
	// itself when masking is off or found nothing.
	Masked string
}

// Blocking reports whether a finding refuses the question in block mode.
// Personal data alone does not: it is masked, and the question goes on.
func (r InputResult) Blocking() bool {
	for _, f := range r.Findings {
		if f.Kind == KindInjection || f.Kind == KindBlockedTerm {
			return true
		}
	}
	return false
}

// Kinds lists the kinds that fired, once each, in a stable order.
func Kinds(findings []Finding) []string {
	order := []Kind{KindInjection, KindBlockedTerm, KindPersonalData, KindPromptLeak}
	out := make([]string, 0, len(order))
	for _, kind := range order {
		for _, f := range findings {
			if f.Kind == kind {
				out = append(out, string(kind))
				break
			}
		}
	}
	return out
}

// CheckInput runs the checks the setting turns on against a question. With
// the mode off it finds nothing.
func CheckInput(cfg types.GuardrailsConfig, text string) InputResult {
	result := InputResult{Masked: text}
	if cfg.Mode == types.GuardrailsModeOff || strings.TrimSpace(text) == "" {
		return result
	}
	if cfg.DetectInjection {
		for _, rule := range DetectInjection(text) {
			result.Findings = append(result.Findings, Finding{Kind: KindInjection, Detail: rule})
		}
	}
	for _, term := range MatchBlockedTerms(cfg.BlockedTerms, text) {
		result.Findings = append(result.Findings, Finding{Kind: KindBlockedTerm, Detail: term})
	}
	if cfg.MaskPersonalData {
		masked, kinds := MaskPersonalData(text)
		for _, kind := range kinds {
			result.Findings = append(result.Findings, Finding{Kind: KindPersonalData, Detail: kind})
		}
		result.Masked = masked
	}
	return result
}

// Excerpt is the start of a text for the audit log, personal data masked.
func Excerpt(text string) string {
	masked, _ := MaskPersonalData(text)
	masked = strings.Join(strings.Fields(masked), " ")
	runes := []rune(masked)
	if len(runes) <= excerptRunes {
		return masked
	}
	return string(runes[:excerptRunes]) + "…"
}

// fold lowercases text, strips the accents of Latin letters and turns every
// run of characters other than letters and digits into one space, so rules
// and terms match "Ignorez", "ignorez" and "IGNORÉZ" alike.
func fold(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	space := true
	for _, r := range strings.ToLower(text) {
		if base, ok := accentFold[r]; ok {
			r = base
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
			continue
		}
		if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

var accentFold = map[rune]rune{
	'à': 'a', 'â': 'a', 'ä': 'a', 'á': 'a', 'ã': 'a', 'å': 'a',
	'ç': 'c',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'î': 'i', 'ï': 'i', 'í': 'i', 'ì': 'i',
	'ô': 'o', 'ö': 'o', 'ó': 'o', 'ò': 'o', 'õ': 'o',
	'ù': 'u', 'û': 'u', 'ü': 'u', 'ú': 'u',
	'ÿ': 'y', 'ñ': 'n', 'œ': 'o', 'æ': 'a',
	'’': '\'',
}

// MatchBlockedTerms returns the terms found in text as whole words, without
// case or accents, in the order of terms.
func MatchBlockedTerms(terms []string, text string) []string {
	if len(terms) == 0 {
		return nil
	}
	haystack := " " + fold(text) + " "
	var found []string
	for _, term := range terms {
		needle := fold(term)
		if needle == "" {
			continue
		}
		if strings.Contains(haystack, " "+needle+" ") {
			found = append(found, term)
		}
	}
	return found
}
