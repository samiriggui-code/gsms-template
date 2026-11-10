package service

import (
	"regexp"
	"strings"
)

// PronunciationRule writes a term the way the voice engine must say it. Pattern is a regular expression (use \b for
// whole words); Spoken may reuse its groups ($1). Displayed text is never changed: only what goes to the voice is.
type PronunciationRule struct {
	Pattern string
	Spoken  string
}

// DictationFix corrects a term the speech recognizer tends to mishear. Pattern is a regular expression (use (?i)\b…\b);
// keep the list short and free of everyday words.
type DictationFix struct {
	Pattern string
	Written string
}

type compiledRule struct {
	re   *regexp.Regexp
	text string
}

// Les deux dictionnaires sont vides dans le socle : chaque appli y ajoute son vocabulaire au démarrage.
var (
	pronunciations []compiledRule
	dictationFixes []compiledRule
)

// RegisterPronunciations adds terms to the speech dictionary. Call it at startup only, before any request is served;
// a malformed pattern panics, as it is a programming error.
func RegisterPronunciations(rules ...PronunciationRule) {
	for _, r := range rules {
		pronunciations = append(pronunciations, compiledRule{regexp.MustCompile(r.Pattern), r.Spoken})
	}
}

// RegisterDictationFixes adds terms to the dictation dictionary. Call it at startup only, like RegisterPronunciations.
func RegisterDictationFixes(fixes ...DictationFix) {
	for _, f := range fixes {
		dictationFixes = append(dictationFixes, compiledRule{regexp.MustCompile(f.Pattern), f.Written})
	}
}

// PronounceForSpeech rend le texte prêt à être prononcé : termes du dictionnaire écrits comme ils se disent.
func PronounceForSpeech(text string) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	for _, p := range pronunciations {
		text = p.re.ReplaceAllString(text, p.text)
	}
	return text
}

// audioEvent reconnaît un événement sonore entre crochets ou parenthèses (« [bruit de fond] », « (musique) »).
var audioEvent = regexp.MustCompile(`[\[(][^\])]*[\])]`)

// CleanDictation applique le dictionnaire de dictée et rend une chaîne vide quand il n'y a que du bruit.
func CleanDictation(text string) string {
	rest := strings.TrimSpace(audioEvent.ReplaceAllString(text, " "))
	if strings.Trim(rest, " .,;:!?…-") == "" {
		return ""
	}
	for _, f := range dictationFixes {
		text = f.re.ReplaceAllString(text, f.text)
	}
	return strings.TrimSpace(audioEvent.ReplaceAllString(text, " "))
}
