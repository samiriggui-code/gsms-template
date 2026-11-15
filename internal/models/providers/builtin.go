package providers

import "github.com/Tencent/WeKnora/internal/models/internal/configcopy"

// Builtins returns independent provider definitions without registering global state.
func Builtins() []*Definition {
	return configcopy.Clone([]*Definition{
		newAnthropicProvider(),
		newAzureOpenaiProvider(),
		newCohereProvider(),
		newElevenlabsProvider(),
		newGeminiProvider(),
		newGenericProvider(),
		newGpustackProvider(),
		newHuggingFaceTEIProvider(),
		newJinaProvider(),
		newLitellmProvider(),
		newNovitaProvider(),
		newNvidiaProvider(),
		newOpenaiProvider(),
		newOpenrouterProvider(),
		newPineconeProvider(),
		newRequestyProvider(),
	})
}
