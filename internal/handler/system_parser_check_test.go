package handler

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParserEngineCheckOverrides_PreservesStoredSecrets(t *testing.T) {
	body := types.ParserEngineConfig{
		MinerUServerAPIKey: types.RedactedSecretPlaceholder,
		DoclingAPIKey:      types.RedactedSecretPlaceholder,
		MinerUEndpoint:     "http://mineru-new",
	}
	existing := &types.ParserEngineConfig{
		MinerUServerAPIKey: "mineru-secret",
		DoclingAPIKey:      "docling-secret",
		MinerUEndpoint:     "http://mineru-old",
	}

	merged := types.MergeParserEngineConfigForUpdate(&body, existing)
	require.NotNil(t, merged)
	overrides := merged.ToOverridesMap()
	assert.Equal(t, "mineru-secret", overrides["mineru_server_api_key"])
	assert.Equal(t, "docling-secret", overrides["docling_api_key"])
	assert.Equal(t, "http://mineru-new", overrides["mineru_endpoint"])
}
