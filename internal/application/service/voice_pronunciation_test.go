package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func emptyVoiceDictionaries(t *testing.T) {
	t.Helper()
	savedSpeech, savedDictation := pronunciations, dictationFixes
	pronunciations, dictationFixes = nil, nil
	t.Cleanup(func() { pronunciations, dictationFixes = savedSpeech, savedDictation })
}

func TestPronounceForSpeechEmptyDictionary(t *testing.T) {
	emptyVoiceDictionaries(t)
	assert.Equal(t, "Le sigle ACME reste tel quel.", PronounceForSpeech("Le sigle ACME reste tel quel."))
	assert.Equal(t, "", PronounceForSpeech(""))
}

func TestPronounceForSpeechRegisteredTerms(t *testing.T) {
	emptyVoiceDictionaries(t)
	RegisterPronunciations(
		PronunciationRule{Pattern: `\bACME\s?([12])\b`, Spoken: "Akmé $1"},
		PronunciationRule{Pattern: `\bACME\b`, Spoken: "Akmé"},
		PronunciationRule{Pattern: `\bXYZ\b`, Spoken: "X Y Z"},
	)
	cases := map[string]string{
		"Niveau ACME 1, puis ACME2 et ACME.":  "Niveau Akmé 1, puis Akmé 2 et Akmé.",
		"Le dossier XYZ.":                     "Le dossier X Y Z.",
		"Le acme en minuscules ne change pas": "Le acme en minuscules ne change pas",
		"ACMEX n'est pas un sigle.":           "ACMEX n'est pas un sigle.",
	}
	for in, want := range cases {
		assert.Equal(t, want, PronounceForSpeech(in), in)
	}
}

func TestCleanDictation(t *testing.T) {
	emptyVoiceDictionaries(t)
	RegisterDictationFixes(DictationFix{Pattern: `(?i)\b(?:akme|acmee)\b`, Written: "ACME"})
	cases := map[string]string{
		"[bruit de fond]":                   "",
		"[bruit de fermeture de sac]":       "",
		"(musique) .":                       "",
		"Parle-moi du dossier Akme.":        "Parle-moi du dossier ACME.",
		"Le dossier acmee [toux] s'il vous": "Le dossier ACME   s'il vous",
		"Une question normale.":             "Une question normale.",
	}
	for in, want := range cases {
		assert.Equal(t, want, CleanDictation(in), in)
	}
}
