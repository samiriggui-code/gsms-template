package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var usagePrices = &types.CostConfig{Currency: "EUR", Prices: map[string]types.ModelPrice{
	"gpt": {InputPerMillion: 2, OutputPerMillion: 8},
}}

func TestUsageDashboardAddsUpTokensCostsAndTimes(t *testing.T) {
	paris, _ := time.LoadLocation("Europe/Paris")
	to := time.Date(2026, 11, 10, 15, 0, 0, 0, paris)
	from := time.Date(2026, 11, 8, 0, 0, 0, 0, paris)
	rows := []UsageRow{
		{
			CreatedAt: to.Add(-time.Hour), ModelID: "gpt", AgentID: "a1", Channel: "web", AgentDurationMs: 1000,
			Usage: &types.TokenUsage{PromptTokens: 1_000_000, CompletionTokens: 100_000, TotalTokens: 1_100_000},
		},
		{
			CreatedAt: from.Add(2 * time.Hour), ModelID: "mistral", AgentID: "a2", Channel: "im", AgentDurationMs: 3000,
			Usage: &types.TokenUsage{PromptTokens: 500, CompletionTokens: 500},
		},
		{CreatedAt: from.Add(3 * time.Hour), ModelID: "gpt", AgentID: "a1", SessionKind: types.SessionKindEvaluation},
	}
	dash := BuildUsageDashboard(rows, usagePrices, from, to, 3, paris)

	require.Equal(t, 3, dash.Totals.Answers)
	require.Equal(t, 1_101_000, dash.Totals.TotalTokens, "a missing total is prompt plus completion")
	require.InDelta(t, 2.8, dash.Totals.Cost, 1e-9)
	require.False(t, dash.Totals.Priced, "mistral has no price")
	require.Equal(t, 1, dash.AnswersWithoutUsage)
	require.Equal(t, int64(2000), dash.AvgLatencyMs)
	require.Equal(t, int64(3000), dash.P95LatencyMs)

	require.Len(t, dash.ByDay, 3)
	require.Equal(t, "2026-11-08", dash.ByDay[0].Key)
	require.Equal(t, 2, dash.ByDay[0].Answers)
	require.Equal(t, 0, dash.ByDay[1].Answers, "an empty day is still listed")
	require.Equal(t, 1, dash.ByDay[2].Answers)

	require.Equal(t, "gpt", dash.ByModel[0].Key, "the most expensive model comes first")
	require.True(t, dash.ByModel[0].Priced)
	require.Len(t, dash.UnpricedModels, 1)
	require.Equal(t, "mistral", dash.UnpricedModels[0].Key)

	channels := map[string]int{}
	for _, b := range dash.ByChannel {
		channels[b.Key] = b.Answers
	}
	require.Equal(t, map[string]int{"web": 1, "im": 1, "evaluation": 1}, channels)

	auto := BuildUsageDashboard([]UsageRow{{CreatedAt: to, Channel: "api", SessionKind: types.SessionKindAutomation}},
		nil, from, to, 3, paris)
	require.Equal(t, "automation", auto.ByChannel[0].Key)
}

func TestCostConfigDropsEmptyPricesAndChecksBounds(t *testing.T) {
	cfg := types.CostConfig{Currency: " usd ", Prices: map[string]types.ModelPrice{
		"a": {InputPerMillion: 1}, "b": {}, "c": {InputPerMillion: -1}, " ": {InputPerMillion: 3},
	}}
	cfg.Normalize()
	require.Equal(t, "USD", cfg.Currency)
	require.Len(t, cfg.Prices, 1)
	require.Empty(t, cfg.Validate())
	cfg.Prices["a"] = types.ModelPrice{OutputPerMillion: 20000}
	require.NotEmpty(t, cfg.Validate())

	var empty *types.Tenant
	require.Equal(t, "EUR", empty.EffectiveCostConfig().Currency)
}

func TestUsageDashboardReadsTheWorkspaceAnswersOnly(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "usage.db")),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	raw, _ := db.DB()
	t.Cleanup(func() { _ = raw.Close() })
	for _, stmt := range []string{
		`CREATE TABLE sessions (id TEXT PRIMARY KEY, tenant_id INTEGER, kind TEXT NOT NULL DEFAULT '',
			deleted_at DATETIME)`,
		`CREATE TABLE messages (id TEXT PRIMARY KEY, session_id TEXT, role TEXT, created_at DATETIME, usage TEXT,
			agent_duration_ms INTEGER DEFAULT 0, agent_id TEXT DEFAULT '', model_id TEXT DEFAULT '',
			channel TEXT DEFAULT '', deleted_at DATETIME)`,
		`CREATE TABLE models (id TEXT PRIMARY KEY, name TEXT, display_name TEXT DEFAULT '', deleted_at DATETIME)`,
		`CREATE TABLE custom_agents (id TEXT PRIMARY KEY, name TEXT, deleted_at DATETIME)`,
	} {
		require.NoError(t, db.Exec(stmt).Error)
	}
	now := time.Now().UTC()
	require.NoError(t, db.Exec(`INSERT INTO sessions (id, tenant_id, deleted_at) VALUES
		('s1', 7, NULL), ('s2', 7, ?), ('s3', 8, NULL)`, now).Error)
	require.NoError(t, db.Exec(`INSERT INTO models (id, name, display_name) VALUES ('gpt', 'openai/gpt', 'GPT')`).Error)
	require.NoError(t, db.Exec(`INSERT INTO custom_agents (id, name) VALUES ('a1', 'Assistant Qualiopi')`).Error)
	insert := `INSERT INTO messages (id, session_id, role, created_at, usage, agent_id, model_id, channel)
		VALUES (?, ?, ?, ?, ?, 'a1', 'gpt', 'web')`
	usage := `{"prompt_tokens": 100, "completion_tokens": 50, "total_tokens": 150}`
	require.NoError(t, db.Exec(insert, "m1", "s1", "assistant", now, usage).Error)
	require.NoError(t, db.Exec(insert, "m2", "s1", "user", now, nil).Error)
	require.NoError(t, db.Exec(insert, "m3", "s2", "assistant", now, usage).Error)
	require.NoError(t, db.Exec(insert, "m4", "s3", "assistant", now, usage).Error)
	require.NoError(t, db.Exec(insert, "m5", "s1", "assistant", now.AddDate(0, 0, -40), usage).Error)

	svc := NewUsageDashboardService(db)
	dash, err := svc.Dashboard(context.Background(), 7, 30, usagePrices, time.UTC)
	require.NoError(t, err)
	require.Equal(t, 2, dash.Totals.Answers, "deleted conversations count, other workspaces and old answers do not")
	require.Equal(t, 300, dash.Totals.TotalTokens)
	require.Equal(t, "GPT", dash.ByModel[0].Label)
	require.Equal(t, "Assistant Qualiopi", dash.ByAgent[0].Label)
}
