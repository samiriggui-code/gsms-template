package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/agent/approval"
	"github.com/Tencent/WeKnora/internal/agent/operations"
	"github.com/Tencent/WeKnora/internal/agent/tools"
	"github.com/Tencent/WeKnora/internal/config"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAgentKnowledgeBaseService struct {
	interfaces.KnowledgeBaseService
	kb *types.KnowledgeBase
}

func (s *fakeAgentKnowledgeBaseService) GetKnowledgeBaseByID(context.Context, string) (*types.KnowledgeBase, error) {
	if s.kb == nil {
		return nil, errors.New("knowledge base not found")
	}
	return s.kb, nil
}

type fakeAgentKnowledgeService struct {
	interfaces.KnowledgeService
	knowledges []*types.Knowledge
	lastFilter types.KnowledgeListFilter
	lastTenant uint64
}

type fakeAgentChatModel struct {
	lastToolNames        []string
	lastToolDescriptions map[string]string
	lastSystemPrompt     string
}

func (*fakeAgentChatModel) Chat(context.Context, []chat.Message, *chat.ChatOptions) (*types.ChatResponse, error) {
	return &types.ChatResponse{}, nil
}

func (m *fakeAgentChatModel) ChatStream(
	_ context.Context, messages []chat.Message, opts *chat.ChatOptions,
) (<-chan types.StreamResponse, error) {
	m.lastToolNames = nil
	m.lastToolDescriptions = map[string]string{}
	m.lastSystemPrompt = ""
	for _, msg := range messages {
		if msg.Role == "system" {
			m.lastSystemPrompt = msg.Content
			break
		}
	}
	if opts != nil {
		for _, tool := range opts.Tools {
			m.lastToolNames = append(m.lastToolNames, tool.Function.Name)
			m.lastToolDescriptions[tool.Function.Name] = tool.Function.Description
		}
	}

	ch := make(chan types.StreamResponse, 1)
	ch <- types.StreamResponse{
		ResponseType: types.ResponseTypeAnswer,
		Content:      "ok",
		Done:         true,
		FinishReason: "stop",
	}
	close(ch)
	return ch, nil
}

func (*fakeAgentChatModel) GetModelName() string { return "fake-chat" }
func (*fakeAgentChatModel) GetModelID() string   { return "fake-chat-id" }

func (s *fakeAgentKnowledgeService) ListPagedKnowledgeByKnowledgeBaseID(
	ctx context.Context,
	_ string,
	page *types.Pagination,
	filter types.KnowledgeListFilter,
) (*types.PageResult, error) {
	s.lastFilter = filter
	s.lastTenant, _ = types.TenantIDFromContext(ctx)

	filtered := make([]*types.Knowledge, 0, len(s.knowledges))
	for _, knowledge := range s.knowledges {
		if filter.ParseStatus != "" && knowledge.ParseStatus != filter.ParseStatus {
			continue
		}
		filtered = append(filtered, knowledge)
	}
	return types.NewPageResult(int64(len(filtered)), page, filtered), nil
}

func toolRegistered(registry *tools.ToolRegistry, name string) bool {
	_, err := registry.GetTool(name)
	return err == nil
}

func toolOffered(names []string, name string) bool {
	for _, got := range names {
		if got == name {
			return true
		}
	}
	return false
}

// TestCreateAgentEngineOpensSandboxToolsOnlyForInstallMode pins the skill
// gate on the skill installer alone for shell_exec. shell_exec follows
// SkillsEnabled (or install mode). list/read/write/edit sandbox file tools
// follow SessionFileStore for ordinary agents, including when skills are
// disabled, but are withheld from the installer: those tools only accept
// /workspace, and the installer must write the skill tree via shell_exec.
func TestWeKnoraAssistantIsAHiddenBuiltinWithOperations(t *testing.T) {
	require.NoError(t, types.LoadBuiltinAgentsConfig(filepath.Join("..", "..", "..", "config")))

	agent := types.GetBuiltinAgent(types.BuiltinWeKnoraAssistantID, 1)
	require.NotNil(t, agent)
	require.NotContains(t, types.GetBuiltinAgentIDs(), types.BuiltinWeKnoraAssistantID)
	require.True(t, types.GrantsOperationCatalog(agent))
	require.True(t, types.UsesWorkspaceModelFallback(agent))
	require.Equal(t, "weknora_assistant", agent.Config.SystemPromptID)
	require.Equal(t, "all", agent.Config.KBSelectionMode)
	require.Equal(t, 24576, agent.Config.MaxCompletionTokens)
	require.Equal(t, types.UnlimitedMaxIterations, agent.Config.MaxIterations)
	require.NotContains(t, agent.Config.AllowedTools, tools.ToolRunOperation,
		"operations are granted by ID, never through the editable allowlist")
	for _, def := range tools.AvailableToolDefinitions() {
		require.NotEqual(t, tools.ToolRunOperation, def.Name)
		require.NotEqual(t, tools.ToolFindOperations, def.Name)
	}

	require.True(t, types.GrantsProductDocs(agent))
	require.NotContains(t, agent.Config.AllowedTools, tools.ToolSearchWeKnoraDocs)
	for _, def := range tools.AvailableToolDefinitions() {
		require.NotEqual(t, tools.ToolSearchWeKnoraDocs, def.Name)
		require.NotEqual(t, tools.ToolReadWeKnoraDoc, def.Name)
	}

	stored := *agent
	stored.IsBuiltin = false
	require.False(t, types.GrantsOperationCatalog(&stored))
	require.False(t, types.GrantsProductDocs(&stored))
}

// The documentation is public, so the grant alone decides: no signed-in user
// is needed, and a shared read-only run still gets it.
func TestRegisterProductDocToolsFollowsTheGrant(t *testing.T) {
	registered := func(cfg *types.AgentConfig) []string {
		registry := tools.NewToolRegistry()
		registerProductDocTools(context.Background(), registry, cfg)
		return registry.ListTools()
	}
	require.ElementsMatch(t, []string{tools.ToolSearchWeKnoraDocs, tools.ToolReadWeKnoraDoc},
		registered(&types.AgentConfig{ProductDocs: true, SharedAgentReadOnly: true}))
	require.Empty(t, registered(&types.AgentConfig{}))
	require.Empty(t, registered(nil))
}

func TestRegisterOperationToolsRequiresGrantAndWebUser(t *testing.T) {
	webUser := types.WithCaller(types.WithPrincipal(context.Background(),
		types.Principal{Type: types.PrincipalWebUser, ID: "u1"}),
		types.Caller{TenantID: 7, UserID: "u1"})
	svc := &agentService{operationDispatcher: operations.NewHandlerDispatcher()}
	registered := func(ctx context.Context, cfg *types.AgentConfig) []string {
		registry := tools.NewToolRegistry()
		svc.registerOperationTools(ctx, registry, cfg)
		return registry.ListTools()
	}

	granted := &types.AgentConfig{OperationsAgentID: types.BuiltinWeKnoraAssistantID}
	require.ElementsMatch(t, []string{tools.ToolFindOperations, tools.ToolRunOperation, tools.ToolOpenPage},
		registered(webUser, granted))
	require.Empty(t, registered(webUser, &types.AgentConfig{}))
	require.Empty(t, registered(webUser, &types.AgentConfig{
		OperationsAgentID: types.BuiltinWeKnoraAssistantID, SharedAgentReadOnly: true,
	}))
	apiKey := types.WithTenantAPIKeyScope(webUser, types.TenantAPIKeyScope{KeyID: 1})
	require.Empty(t, registered(apiKey, granted))
}

func TestRegisterOperationToolsOffersPageToolsByAccessLevel(t *testing.T) {
	webUser := types.WithCaller(types.WithPrincipal(context.Background(),
		types.Principal{Type: types.PrincipalWebUser, ID: "u1"}),
		types.Caller{TenantID: 7, UserID: "u1"})
	svc := &agentService{
		operationDispatcher: operations.NewHandlerDispatcher(),
		toolApprovalGate:    approval.NewGate(nil, nil, nil),
	}
	for level, wantFill := range map[types.AssistantAccessLevel]bool{
		types.AssistantAccessReadOnly:  false,
		types.AssistantAccessConfirm:   true,
		types.AssistantAccessAutoWrite: true,
	} {
		registry := tools.NewToolRegistry()
		svc.registerOperationTools(webUser, registry, &types.AgentConfig{
			OperationsAgentID: types.BuiltinWeKnoraAssistantID, AssistantAccess: level,
		})
		_, err := registry.GetTool(tools.ToolReadPage)
		assert.NoError(t, err, "reading the page is offered at every level")
		_, err = registry.GetTool(tools.ToolViewPage)
		assert.NoError(t, err, "viewing a page is offered at every level")
		_, err = registry.GetTool(tools.ToolSelectTab)
		assert.NoError(t, err, "selecting a tab is offered at every level")
		_, err = registry.GetTool(tools.ToolFillPage)
		assert.Equal(t, wantFill, err == nil, level)
	}
}

func TestRegisterOperationToolsHonorsSuperuserBypass(t *testing.T) {
	for _, tc := range []struct {
		name        string
		crossTenant bool
		superuser   bool
		level       types.AssistantAccessLevel
		wantAllowed bool
	}{
		{"superuser", true, true, types.AssistantAccessConfirm, true},
		{"ordinary viewer", true, false, types.AssistantAccessConfirm, false},
		{"cross-tenant access disabled", false, true, types.AssistantAccessConfirm, false},
		{"superuser stays read-only", true, true, types.AssistantAccessReadOnly, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enforce := true
			ctx := types.WithCaller(types.WithPrincipal(context.Background(),
				types.Principal{Type: types.PrincipalWebUser, ID: "u1"}),
				types.Caller{TenantID: 7, UserID: "u1", Role: types.TenantRoleViewer})
			ctx = context.WithValue(ctx, types.UserContextKey, &types.User{
				ID: "u1", CanAccessAllTenants: tc.superuser,
			})
			svc := &agentService{
				cfg: &config.Config{Tenant: &config.TenantConfig{
					EnableRBAC: &enforce, EnableCrossTenantAccess: tc.crossTenant,
				}},
				operationDispatcher: operations.NewHandlerDispatcher(),
			}
			registry := tools.NewToolRegistry()
			svc.registerOperationTools(ctx, registry, &types.AgentConfig{
				OperationsAgentID: types.BuiltinWeKnoraAssistantID, AssistantAccess: tc.level,
			})
			find, err := registry.GetTool(tools.ToolFindOperations)
			require.NoError(t, err)
			res, err := find.Execute(ctx, []byte(`{"query":"knowledge.delete"}`))
			require.NoError(t, err)
			require.True(t, res.Success)
			if tc.wantAllowed {
				assert.NotContains(t, res.Output, `"unavailable"`)
			} else {
				assert.Contains(t, res.Output, `"unavailable"`)
			}
			// Exercise run_operation too: an allowed call reaches the approval
			// gate, while a withheld one is refused before requesting approval.
			run, err := registry.GetTool(tools.ToolRunOperation)
			require.NoError(t, err)
			res, err = run.Execute(ctx, []byte(`{"operation":"knowledge.delete","params":{"knowledge_id":"k1"}}`))
			require.NoError(t, err)
			if tc.wantAllowed {
				assert.Contains(t, res.Error, "confirmation")
				assert.NotContains(t, res.Error, "unavailable")
			} else {
				assert.Contains(t, res.Error, "unavailable")
			}
		})
	}
}

func TestGetKnowledgeBaseInfos_SharedKnowledgeBaseUsesSourceTenant(t *testing.T) {
	const (
		receiverTenantID = uint64(7)
		sourceTenantID   = uint64(42)
	)
	now := time.Now()
	knowledgeService := &fakeAgentKnowledgeService{
		knowledges: []*types.Knowledge{
			{
				ID:              "shared-doc",
				KnowledgeBaseID: "shared-kb",
				Title:           "shared document",
				ParseStatus:     types.ParseStatusCompleted,
				CreatedAt:       now,
			},
		},
	}
	service := &agentService{
		knowledgeBaseService: &fakeAgentKnowledgeBaseService{
			kb: &types.KnowledgeBase{
				ID:       "shared-kb",
				Name:     "Shared KB",
				Type:     types.KnowledgeBaseTypeDocument,
				TenantID: sourceTenantID,
			},
		},
		knowledgeService: knowledgeService,
	}
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, receiverTenantID)

	infos, err := service.getKnowledgeBaseInfos(ctx, []string{"shared-kb"}, map[string]uint64{"shared-kb": sourceTenantID})

	require.NoError(t, err)
	require.Len(t, infos, 1)
	assert.Equal(t, 1, infos[0].DocCount)
	require.Len(t, infos[0].RecentDocs, 1)
	assert.Equal(t, "shared-doc", infos[0].RecentDocs[0].KnowledgeID)
	assert.Equal(t, sourceTenantID, knowledgeService.lastTenant)
}

func TestGetKnowledgeBaseInfos_ExcludesUnprocessedDocuments(t *testing.T) {
	now := time.Now()
	knowledgeService := &fakeAgentKnowledgeService{
		knowledges: []*types.Knowledge{
			{
				ID:              "doc-processing",
				KnowledgeBaseID: "kb-1",
				Title:           "still parsing",
				FileName:        "processing.pdf",
				FileType:        "pdf",
				ParseStatus:     types.ParseStatusProcessing,
				CreatedAt:       now,
			},
			{
				ID:              "doc-completed",
				KnowledgeBaseID: "kb-1",
				Title:           "ready document",
				FileName:        "ready.pdf",
				FileType:        "pdf",
				ParseStatus:     types.ParseStatusCompleted,
				CreatedAt:       now.Add(-time.Minute),
			},
		},
	}
	service := &agentService{
		knowledgeBaseService: &fakeAgentKnowledgeBaseService{
			kb: &types.KnowledgeBase{
				ID:       "kb-1",
				Name:     "KB",
				Type:     types.KnowledgeBaseTypeDocument,
				TenantID: 1,
			},
		},
		knowledgeService: knowledgeService,
	}

	infos, err := service.getKnowledgeBaseInfos(context.Background(), []string{"kb-1"}, nil)

	require.NoError(t, err)
	require.Len(t, infos, 1)
	assert.Equal(t, types.ParseStatusCompleted, knowledgeService.lastFilter.ParseStatus)
	assert.Equal(t, 1, infos[0].DocCount)
	require.Len(t, infos[0].RecentDocs, 1)
	assert.Equal(t, "doc-completed", infos[0].RecentDocs[0].KnowledgeID)
}

func TestValidateConfigMaxIterationsUnlimited(t *testing.T) {
	s := &agentService{}

	unlimited := &types.AgentConfig{MaxIterations: -1}
	require.NoError(t, s.ValidateConfig(unlimited))
	assert.Equal(t, types.UnlimitedMaxIterations, unlimited.MaxIterations)

	normalized := &types.AgentConfig{MaxIterations: -9}
	require.NoError(t, s.ValidateConfig(normalized))
	assert.Equal(t, types.UnlimitedMaxIterations, normalized.MaxIterations)

	unset := &types.AgentConfig{}
	require.NoError(t, s.ValidateConfig(unset))
	assert.Equal(t, 5, unset.MaxIterations)

	tooHigh := &types.AgentConfig{MaxIterations: MAX_ITERATIONS + 1}
	require.Error(t, s.ValidateConfig(tooHigh))
}

// TestSwitchManagedToolsIgnoreTheAllowlist pins tools.SwitchManagedTools to
// what registerTools does: with every switch off, naming those tools in the
// allowlist must not offer any of them. The agent editor relies on this list
// to tell users that such stored entries have no effect. It covers the
// allowlist path only: registering a listed tool from the allowlist, or no
// longer stripping a web or memory tool, fails it. The code that registers
// MCP tools from their own settings is tested elsewhere.
func TestSwitchManagedToolsIgnoreTheAllowlist(t *testing.T) {
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(7))
	allowed := []string{tools.ToolThinking}
	allowed = append(allowed, tools.SwitchManagedTools()...)
	chatModel := &fakeAgentChatModel{}
	config := &types.AgentConfig{AllowedTools: allowed}

	engine, err := (&agentService{}).CreateAgentEngine(ctx, config, chatModel, nil, nil, "sess-1", "msg-1")
	require.NoError(t, err)
	_, err = engine.Execute(ctx, "sess-1", "msg-1", "hello", nil)
	require.NoError(t, err)

	require.True(t, toolOffered(chatModel.lastToolNames, tools.ToolThinking), "the run must have offered tools at all")
	for _, managed := range tools.SwitchManagedTools() {
		require.False(t, toolOffered(chatModel.lastToolNames, managed),
			"%s follows another agent setting, not the allowlist", managed)
	}
}

func TestRegisterOperationToolsKeepsSystemAdminIndependentOfWorkspaceRole(t *testing.T) {
	for _, enforce := range []bool{true, false} {
		for _, isAdmin := range []bool{true, false} {
			ctx := types.WithCaller(types.WithPrincipal(
				context.Background(),
				types.Principal{
					Type: types.PrincipalWebUser,
					ID:   "u1",
				},
			),
				types.Caller{TenantID: 7, UserID: "u1", Role: types.TenantRoleOwner})
			ctx = context.WithValue(ctx, types.SystemAdminContextKey, isAdmin)
			ctx = context.WithValue(ctx, types.UserContextKey, &types.User{ID: "u1", CanAccessAllTenants: true})
			svc := &agentService{
				cfg: &config.Config{
					Tenant: &config.TenantConfig{
						EnableRBAC:              &enforce,
						EnableCrossTenantAccess: true,
					},
				},
				operationDispatcher: operations.NewHandlerDispatcher(),
			}
			registry := tools.NewToolRegistry()
			svc.registerOperationTools(
				ctx,
				registry,
				&types.AgentConfig{
					OperationsAgentID: types.BuiltinWeKnoraAssistantID,
					AssistantAccess:   types.AssistantAccessReadOnly,
				},
			)
			find, err := registry.GetTool(tools.ToolFindOperations)
			require.NoError(t, err)
			result, err := find.Execute(ctx, []byte(`{"query":"system_admin.list_users"}`))
			require.NoError(t, err)
			if isAdmin {
				assert.NotContains(t, result.Output, `"unavailable"`)
			} else {
				assert.Contains(t, result.Output, "Requires system administrator permission")
			}
		}
	}
}
