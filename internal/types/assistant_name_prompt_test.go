package types

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAssistantIdentityPrompt(t *testing.T) {
	assert.Equal(t, "", AssistantIdentityPrompt("", ""), "rien de choisi : la consigne de base reste seule")
	assert.Equal(t, "", AssistantIdentityPrompt("  ", " "), "espaces seuls : rien")

	both := AssistantIdentityPrompt("Alba", "Atelier Nord")
	assert.Contains(t, both, `organisation "Atelier Nord"`)
	assert.Contains(t, both, `Your name is "Alba"`)

	orgOnly := AssistantIdentityPrompt("", "École du Sud")
	assert.Contains(t, orgOnly, `"École du Sud"`)
	assert.NotContains(t, orgOnly, "Your name is")

	// Un guillemet dans un nom saisi ne casse pas la consigne.
	quoted := AssistantIdentityPrompt(`Al"ba`, `L"école`)
	assert.False(t, strings.Contains(quoted, `Al"ba`) || strings.Contains(quoted, `L"école`))
}
