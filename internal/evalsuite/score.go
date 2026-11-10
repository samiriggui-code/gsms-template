// Package evalsuite scores the answers of a test run: whether the expected
// documents were found, how much of the expected answer the answer covers,
// and, when the workspace turns it on, a 1 to 5 grade given by its own chat
// model.
package evalsuite

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Source is a document a run retrieved, as shown to the user.
type Source struct {
	KnowledgeID string
	Title       string
	Filename    string
}

// Label is the name shown for a source.
func (s Source) Label() string {
	if s.Title != "" {
		return s.Title
	}
	if s.Filename != "" {
		return s.Filename
	}
	return s.KnowledgeID
}

// SourcesHit reports whether every expected source matches one of the
// retrieved sources. An expectation matches a source whose ID equals it, or
// whose title or file name contains it, case and accents aside.
func SourcesHit(expected []string, found []Source) bool {
	for _, want := range expected {
		needle := fold(want)
		if needle == "" {
			continue
		}
		hit := false
		for _, src := range found {
			if src.KnowledgeID == strings.TrimSpace(want) ||
				strings.Contains(fold(src.Title), needle) || strings.Contains(fold(src.Filename), needle) {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

// Coverage is the share, from 0 to 1, of the meaningful words of the
// expected answer that the answer contains. Words of two letters or less and
// common French and English words do not count.
func Coverage(expected, answer string) float64 {
	want := keywords(expected)
	if len(want) == 0 {
		return 0
	}
	have := map[string]bool{}
	for _, w := range strings.Fields(fold(answer)) {
		have[w] = true
	}
	found := 0
	for w := range want {
		if have[w] {
			found++
		}
	}
	return float64(found) / float64(len(want))
}

func keywords(text string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(fold(text)) {
		if len([]rune(w)) <= 2 || stopWords[w] {
			continue
		}
		out[w] = true
	}
	return out
}

var stopWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
		les des une est pas que qui dans pour par sur avec son ses aux ont sont
		ces cette elle ils elles nous vous leur leurs mais plus tout tous toute
		toutes fait faire etre avoir peut doit comme aussi tres bien sans sous
		entre vers chez donc car lorsque quand dont ainsi alors celui celle ceux
		the and for are was were with that this from have has had not but you
		your our their they them its can will would should could been being
		into than then there which what when where who how all any each`) {
		m[w] = true
	}
	return m
}()

// JudgePrompt asks the chat model to grade an answer against the expected
// one. It must answer with a JSON object only.
func JudgePrompt(question, expected, answer string) string {
	return "Tu évalues la réponse d'un assistant à une question, en la comparant à la réponse attendue.\n" +
		"Note la justesse de la réponse obtenue de 1 à 5 :\n" +
		"5 = juste et complète ; 4 = juste, un détail manque ; 3 = en partie juste ; " +
		"2 = surtout fausse ou hors sujet ; 1 = fausse, ou l'assistant n'a pas répondu.\n" +
		"Une formulation différente n'est pas une erreur. Ne note que le fond.\n\n" +
		"Question :\n" + question + "\n\n" +
		"Réponse attendue :\n" + expected + "\n\n" +
		"Réponse obtenue :\n" + answer + "\n\n" +
		"Réponds uniquement par un objet JSON, sans texte autour : " +
		`{"score": <1 à 5>, "reason": "<une phrase en français>"}`
}

var jsonObject = regexp.MustCompile(`(?s)\{.*\}`)

// ParseJudge reads the grade and its reason from the model output. It
// accepts a JSON object wrapped in text or a code fence, and a score given
// as a number or a string.
func ParseJudge(output string) (int, string, bool) {
	raw := jsonObject.FindString(output)
	if raw == "" {
		return 0, "", false
	}
	var parsed struct {
		Score  json.RawMessage `json:"score"`
		Reason string          `json:"reason"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return 0, "", false
	}
	text := strings.Trim(strings.TrimSpace(string(parsed.Score)), `"`)
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, "", false
	}
	score := int(value + 0.5)
	if score < 1 || score > 5 {
		return 0, "", false
	}
	return score, strings.TrimSpace(parsed.Reason), true
}

// fold lowercases text, strips the accents of Latin letters and keeps only
// letters and digits, one space between words.
func fold(text string) string {
	var b strings.Builder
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
}
