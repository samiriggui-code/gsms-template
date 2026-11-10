package types

import (
	"database/sql/driver"
	"encoding/json"
	"strings"
)

// Bounds of the cost settings.
const (
	MaxCostModelPrices   = 200
	MaxCostPerMillion    = 10000.0
	DefaultCostCurrency  = "EUR"
	MaxUsageDashboardDay = 366
)

// ModelPrice is what a chat model costs, per million tokens.
type ModelPrice struct {
	InputPerMillion  float64 `json:"input_per_million"`
	OutputPerMillion float64 `json:"output_per_million"`
}

// CostConfig is the workspace's price list for the cost dashboard. It only
// turns token counts into estimated amounts; it never limits anything.
type CostConfig struct {
	Currency string                `json:"currency"`
	Prices   map[string]ModelPrice `json:"prices"`
}

// Normalize trims the currency and drops empty or negative prices.
func (c *CostConfig) Normalize() {
	c.Currency = strings.ToUpper(strings.TrimSpace(c.Currency))
	if c.Currency == "" {
		c.Currency = DefaultCostCurrency
	}
	prices := map[string]ModelPrice{}
	for id, p := range c.Prices {
		id = strings.TrimSpace(id)
		if id == "" || p.InputPerMillion < 0 || p.OutputPerMillion < 0 {
			continue
		}
		if p.InputPerMillion == 0 && p.OutputPerMillion == 0 {
			continue
		}
		prices[id] = p
	}
	c.Prices = prices
}

// Validate returns a message when the settings are out of bounds.
func (c *CostConfig) Validate() string {
	if len([]rune(c.Currency)) > 8 {
		return "currency must be 8 characters at most"
	}
	if len(c.Prices) > MaxCostModelPrices {
		return "too many model prices"
	}
	for _, p := range c.Prices {
		if p.InputPerMillion > MaxCostPerMillion || p.OutputPerMillion > MaxCostPerMillion {
			return "a price per million tokens is too high"
		}
	}
	return ""
}

// Cost is the estimated amount of a token count under this price list, and
// whether the model has a price at all.
func (c *CostConfig) Cost(modelID string, prompt, completion int) (float64, bool) {
	if c == nil {
		return 0, false
	}
	p, ok := c.Prices[modelID]
	if !ok {
		return 0, false
	}
	return (float64(prompt)*p.InputPerMillion + float64(completion)*p.OutputPerMillion) / 1e6, true
}

// EffectiveCostConfig is the workspace price list, or an empty one.
func (t *Tenant) EffectiveCostConfig() *CostConfig {
	if t == nil || t.CostConfig == nil {
		return &CostConfig{Currency: DefaultCostCurrency, Prices: map[string]ModelPrice{}}
	}
	cfg := *t.CostConfig
	cfg.Normalize()
	return &cfg
}

// Value implements driver.Valuer for JSON storage.
func (c CostConfig) Value() (driver.Value, error) { return json.Marshal(c) }

// Scan implements sql.Scanner for JSON storage.
func (c *CostConfig) Scan(value interface{}) error {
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
