package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// budgetTestUsage is a usage service over one workspace (7) that spent
// 1 000 000 prompt + 1 000 000 completion tokens of "gpt" this month, i.e.
// 10 EUR under usagePrices, plus an older answer that must not count.
func budgetTestUsage(t *testing.T) *UsageDashboardService {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "budget.db")),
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
	} {
		require.NoError(t, db.Exec(stmt).Error)
	}
	now := time.Date(2026, 11, 13, 12, 0, 0, 0, time.Local)
	require.NoError(t, db.Exec(`INSERT INTO sessions (id, tenant_id) VALUES ('s1', 7)`).Error)
	insert := `INSERT INTO messages (id, session_id, role, created_at, usage, model_id) VALUES (?, 's1', 'assistant', ?, ?, 'gpt')`
	usage := `{"prompt_tokens": 1000000, "completion_tokens": 1000000, "total_tokens": 2000000}`
	require.NoError(t, db.Exec(insert, "m1", now.UTC(), usage).Error)
	require.NoError(t, db.Exec(insert, "m2", now.AddDate(0, -1, 0).UTC(), usage).Error)
	svc := NewUsageDashboardService(db)
	svc.now = func() time.Time { return now }
	return svc
}

func budgetTestContext(budget float64, action types.BudgetAction) context.Context {
	cfg := *usagePrices
	cfg.MonthlyBudget = budget
	cfg.BudgetAction = action
	return context.WithValue(context.Background(), types.TenantInfoContextKey,
		&types.Tenant{ID: 7, CostConfig: &cfg})
}

func TestMonthSpendCountsThisMonthOnly(t *testing.T) {
	svc := budgetTestUsage(t)
	spent, err := svc.MonthSpend(context.Background(), 7, usagePrices)
	require.NoError(t, err)
	require.InDelta(t, 10.0, spent, 1e-9)
}

func TestBudgetBlockRefusesOnceSpent(t *testing.T) {
	budgetAlerts.Delete(uint64(7))
	audit := &guardrailsAuditCapture{}
	s := &sessionService{auditLog: audit, usage: budgetTestUsage(t)}
	bus := event.NewEventBus()
	answers, completes := collectAnswers(bus)
	refused, _ := s.guardQuestion(budgetTestContext(5, types.BudgetActionBlock),
		guardrailsTestRequest("Bonjour"), bus, true)
	require.True(t, refused)
	require.Equal(t, []string{DefaultBudgetMessage}, *answers)
	require.Len(t, *completes, 1)
	require.Len(t, audit.entries, 1)
	require.Equal(t, types.AuditActionBudgetExceeded, audit.entries[0].Action)
	require.Equal(t, types.AuditOutcomeDenied, audit.entries[0].Outcome)

	// A second question this month is refused too, without a second entry.
	refused, _ = s.guardQuestion(budgetTestContext(5, types.BudgetActionBlock),
		guardrailsTestRequest("Encore"), bus, true)
	require.True(t, refused)
	require.Len(t, audit.entries, 1)
}

func TestBudgetLogLetsQuestionsThrough(t *testing.T) {
	budgetAlerts.Delete(uint64(7))
	audit := &guardrailsAuditCapture{}
	s := &sessionService{auditLog: audit, usage: budgetTestUsage(t)}
	bus := event.NewEventBus()
	answers, _ := collectAnswers(bus)
	refused, _ := s.guardQuestion(budgetTestContext(5, types.BudgetActionLog),
		guardrailsTestRequest("Bonjour"), bus, false)
	require.False(t, refused)
	require.Empty(t, *answers)
	require.Len(t, audit.entries, 1)
	require.Equal(t, types.AuditOutcomeSuccess, audit.entries[0].Outcome)
}

func TestBudgetUnderCapOrUnsetDoesNothing(t *testing.T) {
	budgetAlerts.Delete(uint64(7))
	audit := &guardrailsAuditCapture{}
	s := &sessionService{auditLog: audit, usage: budgetTestUsage(t)}
	for _, budget := range []float64{0, 50} {
		refused, _ := s.guardQuestion(budgetTestContext(budget, types.BudgetActionBlock),
			guardrailsTestRequest("Bonjour"), event.NewEventBus(), false)
		require.False(t, refused)
	}
	require.Empty(t, audit.entries)
}

func TestCostConfigBudgetNormalize(t *testing.T) {
	cfg := types.CostConfig{MonthlyBudget: -3, BudgetAction: "whatever"}
	cfg.Normalize()
	require.Zero(t, cfg.MonthlyBudget)
	require.Equal(t, types.BudgetActionLog, cfg.BudgetAction)
	cfg.MonthlyBudget = types.MaxMonthlyBudget + 1
	require.NotEmpty(t, cfg.Validate())
	require.False(t, (&types.CostConfig{}).BudgetExceeded(100), "no budget, never exceeded")
	require.True(t, (&types.CostConfig{MonthlyBudget: 10}).BudgetExceeded(10))
}
