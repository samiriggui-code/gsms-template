package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDoclingAndMistralSecretsAreRedactedAndKept(t *testing.T) {
	stored := &ParserEngineConfig{DoclingAPIKey: "docling-secret", MistralOCRAPIKey: "mistral-secret"}

	masked := ParserEngineConfigForResponse(stored, true)
	assert.Equal(t, RedactedSecretPlaceholder, masked.DoclingAPIKey)
	assert.Equal(t, RedactedSecretPlaceholder, masked.MistralOCRAPIKey)
	assert.Equal(t, "docling-secret", stored.DoclingAPIKey)

	overrides := stored.ToOverridesMap()
	assert.Equal(t, "docling-secret", overrides["docling_api_key"])
	assert.Equal(t, "mistral-secret", overrides["mistral_ocr_api_key"])
}
