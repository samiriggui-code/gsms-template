package evalsuite

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSourcesHitWantsEveryExpectedSource(t *testing.T) {
	found := []Source{
		{KnowledgeID: "k-1", Title: "Règlement intérieur 2026", Filename: "reglement.pdf"},
		{KnowledgeID: "k-2", Title: "", Filename: "Procédure_Qualiopi.docx"},
	}
	require.True(t, SourcesHit([]string{"reglement interieur"}, found))
	require.True(t, SourcesHit([]string{"procedure_qualiopi", "k-1"}, found))
	require.False(t, SourcesHit([]string{"règlement", "tarifs"}, found))
	require.True(t, SourcesHit(nil, nil), "no expectation is a hit")
	require.False(t, SourcesHit([]string{"reglement"}, nil))
}

func TestCoverageCountsMeaningfulWords(t *testing.T) {
	expected := "Le délai de rétractation est de 14 jours calendaires."
	full := "Vous disposez de 14 jours calendaires : c'est le délai de rétractation."
	require.InDelta(t, 1.0, Coverage(expected, full), 0.001)
	require.InDelta(t, 0.5, Coverage(expected, "Le délai est de 14 jours."), 0.001)
	require.Equal(t, 0.0, Coverage(expected, "Je ne sais pas."))
	require.Equal(t, 0.0, Coverage("", "anything"))
}

func TestParseJudgeAcceptsWrappedAndStringScores(t *testing.T) {
	score, reason, ok := ParseJudge("```json\n{\"score\": 4, \"reason\": \"Juste, il manque le délai.\"}\n```")
	require.True(t, ok)
	require.Equal(t, 4, score)
	require.Equal(t, "Juste, il manque le délai.", reason)

	score, _, ok = ParseJudge(`Voici : {"score": "5", "reason": "ok"}`)
	require.True(t, ok)
	require.Equal(t, 5, score)

	_, _, ok = ParseJudge(`{"score": 9}`)
	require.False(t, ok)
	_, _, ok = ParseJudge("pas de json")
	require.False(t, ok)
}

func TestJudgePromptCarriesTheThreeTexts(t *testing.T) {
	prompt := JudgePrompt("Q?", "Attendu.", "Obtenu.")
	require.Contains(t, prompt, "Q?")
	require.Contains(t, prompt, "Attendu.")
	require.Contains(t, prompt, "Obtenu.")
}
