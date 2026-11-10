package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

// addRun records a finished run of a whose answer message holds text.
func (f *automationFixture) addRun(t *testing.T, a *types.Automation, status string, finished time.Time, text string) {
	t.Helper()
	msg, err := f.messages.CreateMessage(f.ctx, &types.Message{SessionID: "s-" + a.ID, Content: text})
	require.NoError(t, err)
	run := types.AutomationRun{
		AutomationID: a.ID, TenantID: a.TenantID, ScheduledAt: finished.Add(-time.Minute),
		TriggerKind: types.AutomationRunSchedule, Status: status, SessionID: "s-" + a.ID,
		AssistantMessageID: msg.ID, Answer: "résumé", StartedAt: &finished, FinishedAt: &finished,
	}
	require.NoError(t, f.db.Create(&run).Error)
}

func TestAutomationLatestBriefs(t *testing.T) {
	f := newAutomationFixture(t)
	paris := &types.AutomationTrigger{Type: types.AutomationTriggerCron, Expr: "0 7 * * 1-5", Timezone: "Europe/Paris"}
	brief := f.create(t, types.AutomationPatch{Name: ptr("Brief du matin"), Trigger: paris})
	deadlines := f.create(t, types.AutomationPatch{Name: ptr("Échéances de la semaine"), Trigger: paris})
	audit := f.create(t, types.AutomationPatch{Name: ptr("Point de préparation d'audit mensuel"), Trigger: paris})

	// f.now is 2026-10-19 03:00 in Paris.
	yesterday := time.Date(2026, 10, 18, 5, 0, 0, 0, time.UTC)
	today := time.Date(2026, 10, 19, 0, 30, 0, 0, time.UTC) // 02:30 in Paris, still the 19th
	f.addRun(t, brief, types.AutomationRunSucceeded, yesterday, "Brief d'hier")
	f.addRun(t, brief, types.AutomationRunSucceeded, today, "Brief du jour : deux sessions.")
	f.addRun(t, brief, types.AutomationRunFailed, today.Add(time.Minute), "échec")
	f.addRun(t, deadlines, types.AutomationRunSucceeded, yesterday, "Trois échéances.")

	got, _, err := f.svc.LatestBriefs(f.ctx, "Alba, lis-moi le brief du matin", "")
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "Brief du matin", got[0].Automation)
	require.Equal(t, "Brief du jour : deux sessions.", got[0].Text, "the full answer message, not the summary")
	require.True(t, got[0].Today)
	require.Equal(t, "s-"+brief.ID, got[0].SessionID)

	got, _, err = f.svc.LatestBriefs(f.ctx, "les échéances", "")
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "Échéances de la semaine", got[0].Automation, "accents and case do not matter")
	require.False(t, got[0].Today, "yesterday's result is flagged")

	got, _, err = f.svc.LatestBriefs(f.ctx, "brief", "2026-10-18")
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "Brief d'hier", got[0].Text, "a given day picks that day's result")

	got, names, err := f.svc.LatestBriefs(f.ctx, "le point d'audit", "")
	require.NoError(t, err)
	require.Empty(t, got, "no result yet for the audit review")
	require.Contains(t, names, audit.Name)

	got, _, err = f.svc.LatestBriefs(f.ctx, "", "")
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, "Brief du matin", got[0].Automation, "most recent first")

	_, _, err = f.svc.LatestBriefs(f.ctx, "", "19/10/2026")
	require.Error(t, err)

	// Someone else's automations are never read.
	other := types.WithCaller(f.ctx, types.Caller{TenantID: automationTenant, UserID: "v"})
	other = types.WithPrincipal(other, types.Principal{Type: types.PrincipalWebUser, ID: "v"})
	got, _, err = f.svc.LatestBriefs(other, "brief", "")
	require.NoError(t, err)
	require.Empty(t, got)

	// An automation run cannot read briefs.
	acting := types.WithPrincipal(f.ctx, types.Principal{
		Type: types.PrincipalWebUser, ID: "u", ActingVia: "automation:x",
	})
	_, _, err = f.svc.LatestBriefs(acting, "brief", "")
	require.Error(t, err)
}

func TestLatestBriefsTool(t *testing.T) {
	f := newAutomationFixture(t)
	a := f.create(t, types.AutomationPatch{Name: ptr("Brief du matin")})
	f.addRun(t, a, types.AutomationRunSucceeded, f.now.Add(-time.Hour), "Rien d'urgent.")
	tool := newLatestBriefsTool(f.svc)
	res, err := tool.Execute(f.ctx, json.RawMessage(`{"recherche":"brief du matin"}`))
	require.NoError(t, err)
	require.True(t, res.Success, res.Error)
	require.Contains(t, res.Output, "Rien d'urgent.")
	require.Contains(t, res.Output, "à relire par une personne")

	res, err = tool.Execute(f.ctx, json.RawMessage(`{"recherche":"veille"}`))
	require.NoError(t, err)
	require.True(t, res.Success)
	require.Contains(t, res.Output, "Brief du matin", "lists what exists when nothing matches")

	res, err = tool.Execute(f.ctx, json.RawMessage(`{"inconnu":1`))
	require.NoError(t, err)
	require.False(t, res.Success)
}
