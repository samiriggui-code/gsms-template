package service

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/application/repository"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type sessionDeleteMessageRepo struct {
	interfaces.MessageRepository
}

func (sessionDeleteMessageRepo) GetKnowledgeIDsBySessionID(context.Context, string) ([]string, error) {
	return nil, nil
}

type sessionDeleteWebSearchState struct {
	interfaces.WebSearchStateService
}

func (sessionDeleteWebSearchState) DeleteWebSearchTempKBState(context.Context, string) error {
	return nil
}

func newSessionServiceForDeleteTest(t *testing.T) (*sessionService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.Session{}))
	svc := &sessionService{
		sessionRepo:        repository.NewSessionRepository(db),
		messageRepo:        sessionDeleteMessageRepo{},
		webSearchStateRepo: sessionDeleteWebSearchState{},
	}
	return svc, db
}
