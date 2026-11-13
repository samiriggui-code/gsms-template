package service

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/agent"
	"github.com/Tencent/WeKnora/internal/agent/tools"
	"github.com/Tencent/WeKnora/internal/background"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/require"
)

type stubWorkHandler struct{ interfaces.WorkHandler }

func newBackgroundTestEngine(t *testing.T, registry *tools.ToolRegistry) *agent.AgentEngine {
	t.Helper()
	engine := agent.NewAgentEngine(&types.AgentConfig{MaxIterations: 1}, nil, registry, nil, nil, nil, "s", "")
	require.NotNil(t, engine)
	return engine
}

func TestBackgroundWorkIsDisabledWithoutAHandler(t *testing.T) {
	var nilWork *BackgroundWork
	require.False(t, nilWork.Enabled())
	work := NewBackgroundWork(background.NewMemoryActivityRegistry(nil), background.NewMemoryNoticeInbox(nil))
	require.False(t, work.Enabled())
	require.NotNil(t, work.Listeners)
	work.Handler = stubWorkHandler{}
	require.True(t, work.Enabled())
}

func TestAttachBackgroundWorkRegistersNoWorkToolsWithoutASubmitter(t *testing.T) {
	work := NewBackgroundWork(background.NewMemoryActivityRegistry(nil), background.NewMemoryNoticeInbox(nil))
	work.Handler = stubWorkHandler{}
	s := &agentService{background: work}
	registry := tools.NewToolRegistry()
	engine := newBackgroundTestEngine(t, registry)
	ctx := types.WithSessionOwnerTenantID(context.Background(), 7)

	s.attachBackgroundWork(ctx, engine, registry, "s", "m")

	_, err := registry.GetTool(tools.ToolWorkWait)
	require.Error(t, err, "no submission tool is registered, so the run cannot start background work")
	_, err = registry.GetTool(tools.ToolWorkCancel)
	require.Error(t, err)
}

func TestAttachBackgroundWorkIsANoOpWhenDisabled(t *testing.T) {
	registry := tools.NewToolRegistry()
	engine := newBackgroundTestEngine(t, registry)
	for _, s := range []*agentService{{}, {background: NewBackgroundWork(nil, nil)}} {
		s.attachBackgroundWork(context.Background(), engine, registry, "s", "m")
	}
	require.Empty(t, registry.ListTools())
}
