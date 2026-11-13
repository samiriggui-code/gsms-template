package service

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"gorm.io/gorm"
)

// UsageBucket adds up the answers of one day, model, agent or channel.
type UsageBucket struct {
	Key              string  `json:"key"`
	Label            string  `json:"label"`
	Answers          int     `json:"answers"`
	PromptTokens     int     `json:"prompt_tokens"`
	CompletionTokens int     `json:"completion_tokens"`
	TotalTokens      int     `json:"total_tokens"`
	Cost             float64 `json:"cost"`
	// Priced is false when some answers used a model without a price.
	Priced bool `json:"priced"`
}

// UsageDashboard is the cost and usage picture of a workspace over a period.
type UsageDashboard struct {
	From     time.Time   `json:"from"`
	To       time.Time   `json:"to"`
	Days     int         `json:"days"`
	Currency string      `json:"currency"`
	Totals   UsageBucket `json:"totals"`
	// AnswersWithoutUsage counts answers the model reported no tokens for.
	AnswersWithoutUsage int   `json:"answers_without_usage"`
	AvgLatencyMs        int64 `json:"avg_latency_ms"`
	P95LatencyMs        int64 `json:"p95_latency_ms"`
	// UnpricedModels lists the models used in the period that have no price.
	UnpricedModels []UsageBucket `json:"unpriced_models"`
	ByDay          []UsageBucket `json:"by_day"`
	ByModel        []UsageBucket `json:"by_model"`
	ByAgent        []UsageBucket `json:"by_agent"`
	ByChannel      []UsageBucket `json:"by_channel"`
	// MonthlyBudget and MonthSpent are set when the workspace has a monthly
	// budget: the cap and what the current calendar month cost so far.
	MonthlyBudget float64 `json:"monthly_budget,omitempty"`
	MonthSpent    float64 `json:"month_spent,omitempty"`
}

// UsageRow is one assistant answer as the dashboard reads it.
type UsageRow struct {
	CreatedAt       time.Time
	Usage           *types.TokenUsage
	AgentDurationMs int64
	AgentID         string
	ModelID         string
	Channel         string
	SessionKind     string
}

// UsageDashboardService reads the token usage that every answer already
// records and turns it into totals, trends and estimated costs.
type UsageDashboardService struct {
	db  *gorm.DB
	now func() time.Time
	// spendCache holds the last monthly spend per workspace (monthSpendEntry).
	spendCache sync.Map
}

// NewUsageDashboardService builds the service.
func NewUsageDashboardService(db *gorm.DB) *UsageDashboardService {
	return &UsageDashboardService{db: db, now: time.Now}
}

type usageDBRow struct {
	CreatedAt       time.Time
	Usage           []byte
	AgentDurationMs int64
	AgentID         string
	ModelID         string
	Channel         string
	Kind            string
}

// Dashboard covers the last `days` days, today included. Answers of deleted
// conversations still count: their tokens were spent.
func (s *UsageDashboardService) Dashboard(
	ctx context.Context, tenantID uint64, days int, cfg *types.CostConfig, loc *time.Location,
) (*UsageDashboard, error) {
	if days < 1 {
		days = 30
	}
	if days > types.MaxUsageDashboardDay {
		days = types.MaxUsageDashboardDay
	}
	if loc == nil {
		loc = time.UTC
	}
	now := s.now().In(loc)
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, -(days - 1))

	rows, err := s.loadRows(ctx, tenantID, from)
	if err != nil {
		return nil, err
	}

	dash := BuildUsageDashboard(rows, cfg, from, now, days, loc)
	s.label(ctx, dash)
	if cfg != nil && cfg.MonthlyBudget > 0 {
		dash.MonthlyBudget = cfg.MonthlyBudget
		if spent, err := s.MonthSpend(ctx, tenantID, cfg); err == nil {
			dash.MonthSpent = spent
		}
	}
	return dash, nil
}

// loadRows reads the assistant answers of a workspace since from.
func (s *UsageDashboardService) loadRows(ctx context.Context, tenantID uint64, from time.Time) ([]UsageRow, error) {
	var dbRows []usageDBRow
	err := s.db.WithContext(ctx).Unscoped().Table("messages AS m").
		Select("m.created_at, m.usage, m.agent_duration_ms, m.agent_id, m.model_id, m.channel, s.kind").
		Joins("JOIN sessions AS s ON s.id = m.session_id").
		Where("s.tenant_id = ? AND m.role = ? AND m.created_at >= ?", tenantID, "assistant", from.UTC()).
		Scan(&dbRows).Error
	if err != nil {
		return nil, err
	}
	rows := make([]UsageRow, 0, len(dbRows))
	for _, r := range dbRows {
		row := UsageRow{
			CreatedAt: r.CreatedAt, AgentDurationMs: r.AgentDurationMs, AgentID: r.AgentID,
			ModelID: r.ModelID, Channel: r.Channel, SessionKind: r.Kind,
		}
		if len(r.Usage) > 0 && string(r.Usage) != "null" {
			var u types.TokenUsage
			if json.Unmarshal(r.Usage, &u) == nil {
				row.Usage = &u
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// MonthStart is the start of the calendar month of now, in the server's
// time zone: the period the monthly budget covers.
func MonthStart(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
}

// SumCost estimates what rows cost under cfg's prices. Answers of models
// without a price count for nothing.
func SumCost(rows []UsageRow, cfg *types.CostConfig) float64 {
	total := 0.0
	for _, r := range rows {
		if r.Usage == nil {
			continue
		}
		cost, _ := cfg.Cost(r.ModelID, r.Usage.PromptTokens, r.Usage.CompletionTokens)
		total += cost
	}
	return total
}

// monthSpendTTL is how long a computed monthly spend is reused before the
// messages are read again: the budget check runs on every question.
const monthSpendTTL = time.Minute

type monthSpendEntry struct {
	spent float64
	at    time.Time
	month time.Time
	key   string
}

// MonthSpend estimates what the workspace spent since the start of the
// current month under cfg's prices. The result is cached for a minute per
// workspace and price list.
func (s *UsageDashboardService) MonthSpend(ctx context.Context, tenantID uint64, cfg *types.CostConfig) (float64, error) {
	now := s.now()
	month := MonthStart(now)
	key := ""
	if b, err := json.Marshal(cfg.Prices); err == nil {
		key = string(b)
	}
	if v, ok := s.spendCache.Load(tenantID); ok {
		e := v.(monthSpendEntry)
		if e.month.Equal(month) && e.key == key && now.Sub(e.at) < monthSpendTTL {
			return e.spent, nil
		}
	}
	rows, err := s.loadRows(ctx, tenantID, month)
	if err != nil {
		return 0, err
	}
	spent := SumCost(rows, cfg)
	s.spendCache.Store(tenantID, monthSpendEntry{spent: spent, at: now, month: month, key: key})
	return spent, nil
}

// label fills the model and agent names.
func (s *UsageDashboardService) label(ctx context.Context, dash *UsageDashboard) {
	ids := func(buckets []UsageBucket) []string {
		out := make([]string, 0, len(buckets))
		for _, b := range buckets {
			if b.Key != "" {
				out = append(out, b.Key)
			}
		}
		return out
	}
	names := map[string]string{}
	if list := ids(dash.ByModel); len(list) > 0 {
		var models []struct{ ID, Name, DisplayName string }
		_ = s.db.WithContext(ctx).Unscoped().Table("models").Select("id, name, display_name").
			Where("id IN ?", list).Scan(&models).Error
		for _, m := range models {
			names["m:"+m.ID] = m.Name
			if m.DisplayName != "" {
				names["m:"+m.ID] = m.DisplayName
			}
		}
	}
	if list := ids(dash.ByAgent); len(list) > 0 {
		var agents []struct{ ID, Name string }
		_ = s.db.WithContext(ctx).Unscoped().Table("custom_agents").Select("id, name").
			Where("id IN ?", list).Scan(&agents).Error
		for _, a := range agents {
			names["a:"+a.ID] = a.Name
		}
	}
	apply := func(buckets []UsageBucket, prefix string) {
		for i := range buckets {
			if n := names[prefix+buckets[i].Key]; n != "" {
				buckets[i].Label = n
			}
		}
	}
	apply(dash.ByModel, "m:")
	apply(dash.UnpricedModels, "m:")
	apply(dash.ByAgent, "a:")
}

// usageChannelEvaluation groups the answers of test runs, whatever channel
// they went through. Automation runs are grouped the same way.
const usageChannelEvaluation = "evaluation"

// BuildUsageDashboard adds up answers. It is pure so it can be tested.
func BuildUsageDashboard(
	rows []UsageRow, cfg *types.CostConfig, from, to time.Time, days int, loc *time.Location,
) *UsageDashboard {
	currency := types.DefaultCostCurrency
	if cfg != nil && cfg.Currency != "" {
		currency = cfg.Currency
	}
	dash := &UsageDashboard{From: from, To: to, Days: days, Currency: currency}
	dash.Totals.Priced = true

	byDay := map[string]*UsageBucket{}
	for d := 0; d < days; d++ {
		key := from.AddDate(0, 0, d).Format("2006-01-02")
		byDay[key] = &UsageBucket{Key: key, Label: key, Priced: true}
	}
	byModel, byAgent, byChannel := map[string]*UsageBucket{}, map[string]*UsageBucket{}, map[string]*UsageBucket{}
	get := func(m map[string]*UsageBucket, key string) *UsageBucket {
		b, ok := m[key]
		if !ok {
			b = &UsageBucket{Key: key, Label: key, Priced: true}
			m[key] = b
		}
		return b
	}

	var latencies []int64
	var latencySum int64
	for _, r := range rows {
		prompt, completion, total := 0, 0, 0
		if r.Usage != nil {
			prompt, completion, total = r.Usage.PromptTokens, r.Usage.CompletionTokens, r.Usage.TotalTokens
			if total == 0 {
				total = prompt + completion
			}
		}
		if total == 0 {
			dash.AnswersWithoutUsage++
		}
		cost, priced := cfg.Cost(r.ModelID, prompt, completion)
		if total == 0 {
			priced = true
		}
		channel := r.Channel
		switch r.SessionKind {
		case types.SessionKindEvaluation:
			channel = usageChannelEvaluation
		case types.SessionKindAutomation:
			channel = types.SessionKindAutomation
		}
		buckets := []*UsageBucket{
			&dash.Totals, get(byModel, r.ModelID), get(byAgent, r.AgentID), get(byChannel, channel),
		}
		if b, ok := byDay[r.CreatedAt.In(loc).Format("2006-01-02")]; ok {
			buckets = append(buckets, b)
		}
		for _, b := range buckets {
			b.Answers++
			b.PromptTokens += prompt
			b.CompletionTokens += completion
			b.TotalTokens += total
			b.Cost += cost
			if !priced {
				b.Priced = false
			}
		}
		if r.AgentDurationMs > 0 {
			latencies = append(latencies, r.AgentDurationMs)
			latencySum += r.AgentDurationMs
		}
	}
	if n := len(latencies); n > 0 {
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		dash.AvgLatencyMs = latencySum / int64(n)
		dash.P95LatencyMs = latencies[(n*95+99)/100-1]
	}

	flatten := func(m map[string]*UsageBucket) []UsageBucket {
		out := make([]UsageBucket, 0, len(m))
		for _, b := range m {
			out = append(out, *b)
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Cost != out[j].Cost {
				return out[i].Cost > out[j].Cost
			}
			if out[i].TotalTokens != out[j].TotalTokens {
				return out[i].TotalTokens > out[j].TotalTokens
			}
			return out[i].Key < out[j].Key
		})
		return out
	}
	dash.ByModel = flatten(byModel)
	dash.ByAgent = flatten(byAgent)
	dash.ByChannel = flatten(byChannel)
	for _, b := range dash.ByModel {
		if !b.Priced && b.Key != "" {
			dash.UnpricedModels = append(dash.UnpricedModels, b)
		}
	}
	dash.ByDay = make([]UsageBucket, 0, days)
	for d := 0; d < days; d++ {
		dash.ByDay = append(dash.ByDay, *byDay[from.AddDate(0, 0, d).Format("2006-01-02")])
	}
	return dash
}
