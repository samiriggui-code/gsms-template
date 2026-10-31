package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDetectExplicitSharedMemory(t *testing.T) {
	scope, statement, ok := DetectExplicitSharedMemory("Retiens pour l'équipe : on livre le jeudi")
	require.True(t, ok)
	require.Equal(t, MemoryScopeWorkspace, scope)
	require.Equal(t, "on livre le jeudi", statement)

	scope, statement, ok = DetectExplicitSharedMemory("remember for this assistant: always ask for the order number")
	require.True(t, ok)
	require.Equal(t, MemoryScopeAgent, scope)
	require.Equal(t, "always ask for the order number", statement)

	_, _, ok = DetectExplicitSharedMemory("remember that I like tea")
	require.False(t, ok, "personal directives are not shared")
	_, _, ok = DetectExplicitSharedMemory("retiens pour l'équipe :")
	require.False(t, ok, "a bare directive stores nothing")
}

func TestSharedMemorySubjectRoundTrip(t *testing.T) {
	id := SharedMemorySubjectID(MemoryScopeAgent, "agent-1")
	scope, ref, ok := ParseSharedMemorySubject(id)
	require.True(t, ok)
	require.Equal(t, MemoryScopeAgent, scope)
	require.Equal(t, "agent-1", ref)
	require.Equal(t, MemoryScopeUser, MemoryScopeOfSubject("web_user:alice"))
	_, _, ok = ParseSharedMemorySubject("scope_unknown:x")
	require.False(t, ok)
}
