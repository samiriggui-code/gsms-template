package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newSessionRepositoryForForkTest(t *testing.T) (interfaces.SessionRepository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&types.Session{}, &types.Message{}, &types.MessageArtifactRecord{},
	))

	return NewSessionRepository(db), db
}

func TestCreateForkedPersistsSessionAndCopiedMessages(t *testing.T) {
	repo, db := newSessionRepositoryForForkTest(t)
	ctx := context.Background()
	createdAt := time.Date(2026, 9, 10, 9, 0, 0, 0, time.UTC)

	session := &types.Session{
		ID:                  "fork-1",
		TenantID:            1,
		UserID:              "u1",
		Title:               "原会话（分支）",
		ParentSessionID:     "src",
		ForkedFromMessageID: "u-msg-2",
	}
	messages := []*types.Message{
		{ID: "copy-1", SessionID: "fork-1", Role: "user", CreatedAt: createdAt, KnowledgeID: ""},
		{ID: "copy-2", SessionID: "fork-1", Role: "assistant", CreatedAt: createdAt.Add(time.Second)},
	}

	require.NoError(t, repo.CreateForked(ctx, session, messages))

	got, err := repo.GetByID(ctx, 1, "fork-1")
	require.NoError(t, err)
	require.Equal(t, "fork-1", got.ID, "SkipHooks must keep the ID the service already assigned")
	require.Equal(t, "src", got.ParentSessionID)
	require.Equal(t, "u-msg-2", got.ForkedFromMessageID)

	var stored []*types.Message
	require.NoError(t, db.Where("session_id = ?", "fork-1").Order("created_at ASC, id ASC").Find(&stored).Error)
	require.Equal(t, []string{"copy-1", "copy-2"}, messageIDs(stored))
}

func TestCreateForkedRefusesADeletedWebOwner(t *testing.T) {
	repo, db := newSessionRepositoryForForkTest(t)
	migrateUsers(t, db)
	owner := "11111111-2222-3333-4444-555555555555"
	require.NoError(t, db.Create(&types.User{
		ID: owner, Username: "alice", Email: "alice@example.com", PasswordHash: "x",
	}).Error)
	require.NoError(t, db.Where("id = ?", owner).Delete(&types.User{}).Error)

	err := repo.CreateForked(context.Background(), &types.Session{ID: "fork-x", TenantID: 1, UserID: owner}, nil)

	require.ErrorIs(t, err, errWebUserDeleted)
}

func TestCreateForkedAllowsEmptyHistory(t *testing.T) {
	repo, _ := newSessionRepositoryForForkTest(t)
	ctx := context.Background()

	session := &types.Session{ID: "fork-empty", TenantID: 1, UserID: "u1", Title: "first"}
	require.NoError(t, repo.CreateForked(ctx, session, nil))

	got, err := repo.GetByID(ctx, 1, "fork-empty")
	require.NoError(t, err)
	require.Equal(t, "fork-empty", got.ID)
}
