package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newSessionListFilterRepo(t *testing.T) (*sessionRepository, *gorm.DB) {
	t.Helper()
	repo, db := newSessionRepositoryForTest(t)
	require.NoError(t, db.AutoMigrate(&testIMChannelSession{}, &types.Message{}))
	return repo.(*sessionRepository), db
}

func addSessionMessage(t *testing.T, db *gorm.DB, sessionID string) *types.Message {
	t.Helper()
	msg := &types.Message{SessionID: sessionID, Role: "user", Content: "bonjour"}
	require.NoError(t, db.Create(msg).Error)
	return msg
}

func setSessionAssistant(t *testing.T, db *gorm.DB, sessionID, agentID string) {
	t.Helper()
	state := &types.SessionLastRequestState{AgentID: agentID}
	require.NoError(t, db.Model(&types.Session{}).Where("id = ?", sessionID).
		UpdateColumn("agent_config", state).Error)
}

func setSessionUpdatedAt(t *testing.T, db *gorm.DB, sessionID string, at time.Time) {
	t.Helper()
	require.NoError(t, db.Model(&types.Session{}).Where("id = ?", sessionID).
		UpdateColumn("updated_at", at).Error)
}

func listSessionIDs(t *testing.T, repo *sessionRepository, q types.SessionListQuery) []string {
	t.Helper()
	q.Page, q.PageSize = 1, 50
	items, total, err := repo.QueryPaged(context.Background(), &q)
	require.NoError(t, err)
	require.EqualValues(t, len(items), total, "the count must apply the same filters as the rows")
	return listItemIDsForTest(items)
}

func TestQueryPagedHasMessagesHidesEmptySessions(t *testing.T) {
	repo, db := newSessionListFilterRepo(t)
	withMessage := createSessionForTest(t, db, 1, "alice")
	addSessionMessage(t, db, withMessage.ID)
	empty := createSessionForTest(t, db, 1, "alice")
	cleared := createSessionForTest(t, db, 1, "alice")
	clearedMsg := addSessionMessage(t, db, cleared.ID)
	require.NoError(t, db.Delete(clearedMsg).Error)

	require.Equal(t, []string{withMessage.ID},
		listSessionIDs(t, repo, types.SessionListQuery{TenantID: 1, UserID: "alice", HasMessages: true}))
	require.ElementsMatch(t, []string{withMessage.ID, empty.ID, cleared.ID},
		listSessionIDs(t, repo, types.SessionListQuery{TenantID: 1, UserID: "alice"}),
		"without the filter nothing changes")

	var stored int64
	require.NoError(t, db.Model(&types.Session{}).Where("id = ?", empty.ID).Count(&stored).Error)
	require.EqualValues(t, 1, stored, "an empty session is hidden, never deleted")
}

func TestQueryPagedAssistantFilter(t *testing.T) {
	repo, db := newSessionListFilterRepo(t)
	first := createSessionForTest(t, db, 1, "alice")
	setSessionAssistant(t, db, first.ID, "agent-1")
	other := createSessionForTest(t, db, 1, "alice")
	setSessionAssistant(t, db, other.ID, "agent-2")
	_ = createSessionForTest(t, db, 1, "alice") // no request yet

	require.Equal(t, []string{first.ID},
		listSessionIDs(t, repo, types.SessionListQuery{TenantID: 1, UserID: "alice", AssistantID: "agent-1"}))
}

func TestQueryPagedActivityWindow(t *testing.T) {
	repo, db := newSessionListFilterRepo(t)
	now := time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)
	recent := createSessionForTest(t, db, 1, "alice")
	setSessionUpdatedAt(t, db, recent.ID, now.Add(-24*time.Hour))
	old := createSessionForTest(t, db, 1, "alice")
	setSessionUpdatedAt(t, db, old.ID, now.Add(-40*24*time.Hour))

	cutoff := now.Add(-30 * 24 * time.Hour)
	require.Equal(t, []string{recent.ID},
		listSessionIDs(t, repo, types.SessionListQuery{TenantID: 1, UserID: "alice", ActiveFrom: &cutoff}))
	require.Equal(t, []string{old.ID},
		listSessionIDs(t, repo, types.SessionListQuery{TenantID: 1, UserID: "alice", ActiveTo: &cutoff}))
}

// Filters may only narrow the list: none of them can reach another owner's or
// another tenant's conversations.
func TestQueryPagedFiltersKeepTenantAndOwnerIsolation(t *testing.T) {
	repo, db := newSessionListFilterRepo(t)
	now := time.Now().UTC()
	from := now.Add(-time.Hour)
	to := now.Add(time.Hour)

	create := func(tenantID uint64, owner string) *types.Session {
		s := createSessionForTest(t, db, tenantID, owner)
		addSessionMessage(t, db, s.ID)
		setSessionAssistant(t, db, s.ID, "agent-1")
		setSessionUpdatedAt(t, db, s.ID, now)
		return s
	}
	alice := create(1, "alice")
	bob := create(1, "bob")
	_ = create(2, "alice")

	filtered := types.SessionListQuery{
		TenantID: 1, Keyword: "session", AssistantID: "agent-1", HasMessages: true,
		ActiveFrom: &from, ActiveTo: &to,
	}

	asAlice := filtered
	asAlice.UserID = "alice"
	require.Equal(t, []string{alice.ID}, listSessionIDs(t, repo, asAlice))

	asBob := filtered
	asBob.UserID = "bob"
	require.Equal(t, []string{bob.ID}, listSessionIDs(t, repo, asBob))
}
