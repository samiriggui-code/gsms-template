package session

import (
	"net/url"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

func TestApplySessionListParamsLeavesFiltersOffWhenAbsent(t *testing.T) {
	q := &types.SessionListQuery{}
	require.NoError(t, applySessionListParams(q, url.Values{}))
	require.Equal(t, &types.SessionListQuery{}, q)
}

func TestApplySessionListParamsReadsEveryFilter(t *testing.T) {
	q := &types.SessionListQuery{}
	require.NoError(t, applySessionListParams(q, url.Values{
		"assistant_id": {" agent-1 "},
		"has_messages": {"true"},
		"active_from":  {"2026-10-01T00:00:00Z"},
		"active_to":    {"2026-11-01T00:00:00+01:00"},
	}))
	require.Equal(t, "agent-1", q.AssistantID)
	require.True(t, q.HasMessages)
	require.True(t, q.ActiveFrom.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)))
	require.True(t, q.ActiveTo.Equal(time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)))
}

func TestApplySessionListParamsRejectsInvalidValues(t *testing.T) {
	for name, params := range map[string]url.Values{
		"has_messages": {"has_messages": {"peut-etre"}},
		"active_from":  {"active_from": {"2026-10-01"}},
		"active_to":    {"active_to": {"demain"}},
		"reversed": {
			"active_from": {"2026-11-02T00:00:00Z"},
			"active_to":   {"2026-11-01T00:00:00Z"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.Error(t, applySessionListParams(&types.SessionListQuery{}, params))
		})
	}
}
