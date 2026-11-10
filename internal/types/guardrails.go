package types

import (
	"database/sql/driver"
	"encoding/json"
	"strings"
)

// GuardrailsMode says what the workspace does when a check fires.
type GuardrailsMode string

const (
	// GuardrailsModeOff runs no check.
	GuardrailsModeOff GuardrailsMode = "off"
	// GuardrailsModeLog records what fired and changes nothing for the user.
	// It is the mode of a workspace that never saved the setting.
	GuardrailsModeLog GuardrailsMode = "log"
	// GuardrailsModeBlock answers a flagged question with the refusal message
	// instead of calling the model, and masks personal data before the model.
	GuardrailsModeBlock GuardrailsMode = "block"
)

// Valid reports whether m is a known mode.
func (m GuardrailsMode) Valid() bool {
	switch m {
	case GuardrailsModeOff, GuardrailsModeLog, GuardrailsModeBlock:
		return true
	}
	return false
}

// Bounds of the workspace guardrails setting.
const (
	MaxGuardrailsBlockedTerms        = 200
	MaxGuardrailsBlockedTermRunes    = 100
	MaxGuardrailsBlockedMessageRunes = 500
)

// AuditActionGuardrailsTriggered is written each time a check fires on a
// question or an answer. Outcome is denied when the question was refused and
// success when it was only recorded. Details hold the kinds that fired, the
// channel and an excerpt with personal data masked.
const AuditActionGuardrailsTriggered AuditAction = "guardrails.triggered"

// GuardrailsConfig is the workspace guardrails setting, stored as JSONB on the
// tenant. A workspace that never saved it gets DefaultGuardrailsConfig.
type GuardrailsConfig struct {
	Mode GuardrailsMode `json:"mode"`
	// DetectInjection flags questions that try to override the instructions
	// or reveal the system prompt.
	DetectInjection bool `json:"detect_injection"`
	// MaskPersonalData masks e-mails, phone numbers, IBANs, social security
	// and card numbers in the server logs and the audit excerpt; in block mode
	// also in the question sent to the model.
	MaskPersonalData bool `json:"mask_personal_data"`
	// DetectPromptLeak flags answers that copy the agent's system prompt.
	DetectPromptLeak bool `json:"detect_prompt_leak"`
	// BlockedTerms are words or phrases the workspace refuses, matched without
	// case or accents.
	BlockedTerms []string `json:"blocked_terms"`
	// BlockedMessage is the answer of a refused question; empty uses the
	// default text.
	BlockedMessage string `json:"blocked_message"`
}

// DefaultGuardrailsConfig is the setting of a workspace that never saved one:
// every check on, nothing refused.
func DefaultGuardrailsConfig() GuardrailsConfig {
	return GuardrailsConfig{
		Mode:             GuardrailsModeLog,
		DetectInjection:  true,
		MaskPersonalData: true,
		DetectPromptLeak: true,
		BlockedTerms:     []string{},
	}
}

// Normalize resets an unknown mode to log, trims and deduplicates the blocked
// terms (case-insensitively) and trims the refusal message. It does not
// enforce the bounds; Validate does.
func (c *GuardrailsConfig) Normalize() {
	if !c.Mode.Valid() {
		c.Mode = GuardrailsModeLog
	}
	seen := make(map[string]bool, len(c.BlockedTerms))
	terms := make([]string, 0, len(c.BlockedTerms))
	for _, term := range c.BlockedTerms {
		term = strings.Join(strings.Fields(term), " ")
		key := strings.ToLower(term)
		if term == "" || seen[key] {
			continue
		}
		seen[key] = true
		terms = append(terms, term)
	}
	c.BlockedTerms = terms
	c.BlockedMessage = strings.TrimSpace(c.BlockedMessage)
}

// Validate reports the first bound the setting exceeds, as a message for the
// API caller, or "" when it fits.
func (c *GuardrailsConfig) Validate() string {
	if len(c.BlockedTerms) > MaxGuardrailsBlockedTerms {
		return "blocked_terms holds at most 200 entries"
	}
	for _, term := range c.BlockedTerms {
		if len([]rune(term)) > MaxGuardrailsBlockedTermRunes {
			return "each blocked term is at most 100 characters"
		}
	}
	if len([]rune(c.BlockedMessage)) > MaxGuardrailsBlockedMessageRunes {
		return "blocked_message is at most 500 characters"
	}
	return ""
}

// EffectiveGuardrails is the workspace setting, or the default when the
// workspace never saved one.
func (t *Tenant) EffectiveGuardrails() GuardrailsConfig {
	if t == nil || t.GuardrailsConfig == nil {
		return DefaultGuardrailsConfig()
	}
	cfg := *t.GuardrailsConfig
	cfg.BlockedTerms = append([]string(nil), cfg.BlockedTerms...)
	cfg.Normalize()
	return cfg
}

// Value implements driver.Valuer for JSON storage.
func (c GuardrailsConfig) Value() (driver.Value, error) { return json.Marshal(c) }

// Scan implements sql.Scanner for JSON storage.
func (c *GuardrailsConfig) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var b []byte
	switch v := value.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return nil
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, c)
}
