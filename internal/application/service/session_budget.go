package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/Tencent/WeKnora/internal/event"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

// DefaultBudgetMessage answers a question refused because the workspace
// spent its monthly budget.
const DefaultBudgetMessage = "Le budget mensuel de l'espace est atteint. " +
	"Les questions reprendront le mois prochain ou quand l'administrateur relèvera le plafond."

// budgetAlerts remembers the workspaces whose overrun was already recorded
// this month, so the audit log gets one entry per month, not one per question.
var budgetAlerts sync.Map // tenantID -> month start (time.Time)

// guardBudget checks the workspace's monthly budget before a question is
// answered. Once the budget is spent it records the overrun once a month and,
// when the workspace chose to block, streams the budget message as the answer
// and returns true: the caller must then stop. Any failure to read the spend
// lets the question through: the cap must never break the chat.
func (s *sessionService) guardBudget(
	ctx context.Context, req *types.QARequest, eventBus *event.EventBus, agentMode bool,
) bool {
	if s.usage == nil || req == nil || req.Session == nil {
		return false
	}
	cfg := s.workspaceCostConfig(ctx, req.Session.TenantID)
	if cfg.MonthlyBudget <= 0 {
		return false
	}
	spent, err := s.usage.MonthSpend(ctx, req.Session.TenantID, cfg)
	if err != nil {
		logger.Warnf(ctx, "Budget: spend of workspace %d not read, question let through: %v", req.Session.TenantID, err)
		return false
	}
	if !cfg.BudgetExceeded(spent) {
		return false
	}
	block := cfg.BudgetAction == types.BudgetActionBlock
	s.recordBudgetOverrun(ctx, req, cfg, spent, block)
	if !block {
		return false
	}
	logger.Infof(ctx, "Budget: workspace %d spent %.2f of %.2f %s, question refused",
		req.Session.TenantID, spent, cfg.MonthlyBudget, cfg.Currency)
	s.emitRefusal(ctx, req, eventBus, DefaultBudgetMessage, agentMode)
	return true
}

// workspaceCostConfig is the cost setting of the workspace that owns the
// conversation, or an empty one when it cannot be read.
func (s *sessionService) workspaceCostConfig(ctx context.Context, tenantID uint64) *types.CostConfig {
	if tenant, ok := types.TenantInfoFromContext(ctx); ok && tenant != nil && tenant.ID == tenantID {
		return tenant.EffectiveCostConfig()
	}
	if s.tenantService == nil || tenantID == 0 {
		return (*types.Tenant)(nil).EffectiveCostConfig()
	}
	tenant, err := s.tenantService.GetTenantByID(ctx, tenantID)
	if err != nil {
		return (*types.Tenant)(nil).EffectiveCostConfig()
	}
	return tenant.EffectiveCostConfig()
}

// recordBudgetOverrun writes one audit entry per workspace and month.
func (s *sessionService) recordBudgetOverrun(
	ctx context.Context, req *types.QARequest, cfg *types.CostConfig, spent float64, block bool,
) {
	month := MonthStart(time.Now())
	if prev, loaded := budgetAlerts.Swap(req.Session.TenantID, month); loaded && prev.(time.Time).Equal(month) {
		return
	}
	logger.Warnf(ctx, "Budget: workspace %d spent %.2f %s, over its monthly budget of %.2f (block=%v)",
		req.Session.TenantID, spent, cfg.Currency, cfg.MonthlyBudget, block)
	if s.auditLog == nil {
		return
	}
	details, err := json.Marshal(map[string]interface{}{
		"monthly_budget": cfg.MonthlyBudget,
		"spent":          fmt.Sprintf("%.2f", spent),
		"currency":       cfg.Currency,
		"action":         cfg.BudgetAction,
		"month":          month.Format("2006-01"),
	})
	if err != nil {
		return
	}
	outcome := types.AuditOutcomeSuccess
	if block {
		outcome = types.AuditOutcomeDenied
	}
	_ = s.auditLog.Log(ctx, &types.AuditLog{
		TenantID:   req.Session.TenantID,
		Action:     types.AuditActionBudgetExceeded,
		ScopeType:  "session",
		ScopeID:    req.Session.ID,
		TargetType: "message",
		TargetID:   req.UserMessageID,
		Outcome:    outcome,
		Details:    types.JSON(details),
	})
}
