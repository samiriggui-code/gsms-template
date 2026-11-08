package types

import "strings"

// AssistantIdentityPrompt is appended to a system prompt so every chat mode (quick answer, fallback, intents, agents)
// introduces itself on behalf of the workspace's organisation and, when the organisation chose one, under its own
// assistant name. Both are labels set by the organisation, never instructions.
func AssistantIdentityPrompt(assistantName, organisation string) string {
	clean := func(v string) string { return strings.TrimSpace(strings.ReplaceAll(v, "\"", "")) }
	assistantName, organisation = clean(assistantName), clean(organisation)
	var b strings.Builder
	if organisation != "" {
		b.WriteString("\n\nYou work for the organisation \"" + organisation + "\"; speak on its behalf.")
	}
	if assistantName != "" {
		b.WriteString("\n\nYour name is \"" + assistantName + "\". Use it when you refer to yourself; " +
			"never present yourself under another product or company name.")
	}
	return b.String()
}
