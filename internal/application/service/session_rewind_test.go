package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

type fakeLiveRunReader struct {
	assistantID string
}

func (f *fakeLiveRunReader) GetLiveRun(context.Context, string) (string, string, error) {
	if f == nil {
		return "", "", nil
	}
	return f.assistantID, "req", nil
}

type fakeRewindStream struct {
	fakeLiveRunReader
	dropped []string
}

func (f *fakeRewindStream) DropMessageStreams(_ context.Context, _ string, messageIDs []string) error {
	f.dropped = append(f.dropped, messageIDs...)
	return nil
}

type fakeRewindKnowledge struct{ deleted []string }

func (f *fakeRewindKnowledge) DeleteMessageKnowledge(_ context.Context, knowledgeID string) {
	f.deleted = append(f.deleted, knowledgeID)
}

type fakeRewindSuggestions struct{ deleted []string }

func (f *fakeRewindSuggestions) DeleteByMessageID(_ context.Context, _ uint64, _, messageID string) error {
	f.deleted = append(f.deleted, messageID)
	return nil
}

func newRewindFixture(t *testing.T, messages []*types.Message) (*SessionRewindService, *fakeMessageStore) {
	t.Helper()
	sessions := newFakeSessionStore(&types.Session{ID: "src", TenantID: 1, UserID: "u1", Title: "Conversation"})
	msgs := newFakeMessageStore(messages)
	return NewSessionRewindService(sessions, msgs, nil, nil), msgs
}

func twoTurns() []*types.Message {
	return append(completedTurn("u-1", "a-1", 0), completedTurn("u-2", "a-2", 10*time.Second)...)
}

func messageIDs(messages []*types.Message) []string {
	ids := make([]string, 0, len(messages))
	for _, m := range messages {
		if m != nil {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

func TestRewindUserPointDeletesItselfAndWhatFollows(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-2")

	require.NoError(t, err)
	require.Equal(t, 2, got.DeletedMessages)
	require.False(t, got.WorkspaceReset)
	require.Empty(t, got.Reason)
	require.NotNil(t, msgs.lastDeleteInclusive)
	require.True(t, *msgs.lastDeleteInclusive)
	require.Equal(t, []string{"u-1", "a-1"}, messageIDs(msgs.messages))
}

func TestRewindAssistantPointKeepsItself(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "a-1")

	require.NoError(t, err)
	require.Equal(t, 2, got.DeletedMessages)
	require.NotNil(t, msgs.lastDeleteInclusive)
	require.False(t, *msgs.lastDeleteInclusive)
	require.Equal(t, []string{"u-1", "a-1"}, messageIDs(msgs.messages))
}

func TestRewindFirstUserMessageClearsConversation(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-1")

	require.NoError(t, err)
	require.Equal(t, 4, got.DeletedMessages)
	require.Empty(t, msgs.messages)
}

func TestRewindIsBusyWhileATurnRuns(t *testing.T) {
	incompletePoint := completedTurn("u-1", "a-1", 0)
	incompletePoint[1].IsCompleted = false
	incompleteLater := twoTurns()
	incompleteLater[3].IsCompleted = false
	for name, tc := range map[string]struct {
		messages []*types.Message
		point    string
		live     bool
	}{
		"incomplete rewind point": {incompletePoint, "a-1", false},
		"incomplete later turn":   {incompleteLater, "u-1", false},
		"live run":                {twoTurns(), "u-2", true},
	} {
		t.Run(name, func(t *testing.T) {
			svc, msgs := newRewindFixture(t, tc.messages)
			if tc.live {
				svc.liveRuns = &fakeLiveRunReader{assistantID: "a-live"}
			}

			got, err := svc.Rewind(context.Background(), 1, "u1", "src", tc.point)

			require.ErrorIs(t, err, ErrRewindSourceBusy)
			require.Nil(t, got)
			require.Equal(t, 0, msgs.deleteFromCalls)
		})
	}
}

func TestRewindIncompleteTurnPastOldestPageIsBusy(t *testing.T) {
	history := make([]*types.Message, 0, 1001)
	for i := 0; i < 1000; i++ {
		history = append(history, &types.Message{
			ID: fmt.Sprintf("old-%04d", i), SessionID: "src", Role: "user",
			CreatedAt: forkBase.Add(time.Duration(i) * time.Millisecond),
		})
	}
	history = append(history, &types.Message{
		ID: "late-a", SessionID: "src", Role: "assistant", CreatedAt: forkBase.Add(time.Second),
	})
	svc, msgs := newRewindFixture(t, history)

	_, err := svc.Rewind(context.Background(), 1, "u1", "src", "old-0000")

	require.ErrorIs(t, err, ErrRewindSourceBusy)
	require.Equal(t, 0, msgs.deleteFromCalls)
}

func TestRewindRejectsBadRequests(t *testing.T) {
	withSystem := append(completedTurn("u-1", "a-1", 0), &types.Message{
		ID: "sys-1", SessionID: "src", Role: "system", CreatedAt: forkBase.Add(5 * time.Second),
	})
	for name, tc := range map[string]struct {
		owner, caller, session, point string
		want                          error
	}{
		"system role":          {"u1", "u1", "src", "sys-1", ErrRewindMessageRole},
		"foreign caller":       {"u1", "other", "src", "u-1", ErrRewindSessionNotFound},
		"empty owner":          {"", "u1", "src", "u-1", ErrRewindSessionNotFound},
		"empty caller":         {"", "", "src", "u-1", ErrRewindSessionNotFound},
		"missing session":      {"u1", "u1", "missing", "u-1", ErrRewindSessionNotFound},
		"message elsewhere":    {"u1", "u1", "src", "other-msg", ErrRewindMessageNotFound},
		"unknown rewind point": {"u1", "u1", "src", "nope", ErrRewindMessageNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			messages := append([]*types.Message(nil), withSystem...)
			messages = append(messages, &types.Message{ID: "other-msg", SessionID: "other", Role: "user"})
			svc, msgs := newRewindFixture(t, messages)
			svc.sessions.(*fakeSessionStore).source.UserID = tc.owner

			got, err := svc.Rewind(context.Background(), 1, tc.caller, tc.session, tc.point)

			require.ErrorIs(t, err, tc.want)
			require.Nil(t, got)
			require.Equal(t, 0, msgs.deleteFromCalls)
		})
	}
}

func TestRewindRetriesDelete(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())
	msgs.deleteFromFailTimes = 2

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-2")

	require.NoError(t, err)
	require.Equal(t, 2, got.DeletedMessages)
	require.Equal(t, 3, msgs.deleteFromCalls)
}

func TestRewindDeleteFailureIsAnError(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())
	msgs.deleteFromErr = errors.New("db down")

	_, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-2")

	require.Error(t, err)
	require.NotErrorIs(t, err, ErrRewindSourceBusy)
	require.Len(t, msgs.messages, 4)
}

func TestRewindCanceledRequestStillDeletes(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := svc.Rewind(ctx, 1, "u1", "src", "u-2")

	require.NoError(t, err)
	require.Equal(t, 2, got.DeletedMessages)
	require.Equal(t, []string{"u-1", "a-1"}, messageIDs(msgs.messages))
}

func TestRewindCleansWhatHangsOffDeletedMessages(t *testing.T) {
	messages := twoTurns()
	messages[3].Artifacts = types.MessageArtifacts{{URL: "blob://a2", FileName: "out.txt"}}
	messages[3].KnowledgeID = "k-a2"
	svc, msgs := newRewindFixture(t, messages)
	streams := &fakeRewindStream{}
	knowledge := &fakeRewindKnowledge{}
	suggestions := &fakeRewindSuggestions{}
	svc.liveRuns, svc.knowledge, svc.suggestions = streams, knowledge, suggestions

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "a-1")

	require.NoError(t, err)
	require.Equal(t, 2, got.DeletedMessages)
	require.Equal(t, []types.ArtifactRef{{MessageID: "a-2", Position: 0}}, msgs.tombstoned)
	require.Equal(t, []string{"u-2", "a-2"}, streams.dropped)
	require.Equal(t, []string{"k-a2"}, knowledge.deleted)
	require.Equal(t, []string{"u-2", "a-2"}, suggestions.deleted)
}

func TestRewindWaitsForAHeldTurn(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())
	gate := NewSessionBusyGate()
	svc.busyGate = gate
	sessionSvc := &sessionService{busyGate: gate}

	_, release, err := sessionSvc.holdTurn(context.Background(), "src")
	require.NoError(t, err)

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-2")
	require.ErrorIs(t, err, ErrRewindSourceBusy)
	require.Nil(t, got)
	require.Equal(t, 0, msgs.deleteFromCalls)

	release()
	got, err = svc.Rewind(context.Background(), 1, "u1", "src", "u-2")
	require.NoError(t, err)
	require.Equal(t, 2, got.DeletedMessages)
}

func TestRewindLockIsSharedAcrossServiceInstances(t *testing.T) {
	gate := NewSessionBusyGate()
	unlock, err := gate.TryLockRewind("src")
	require.NoError(t, err)
	svc, msgs := newRewindFixture(t, twoTurns())
	svc.busyGate = gate

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-2")

	require.ErrorIs(t, err, ErrRewindSourceBusy)
	require.Nil(t, got)
	require.Equal(t, 0, msgs.deleteFromCalls)
	unlock()
}

func TestRewindLiveBackgroundWorkIsBusy(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())
	svc.activity = liveActivityRegistry(t, interfaces.SessionRef{TenantID: 1, SessionID: "src"})

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-2")

	require.ErrorIs(t, err, ErrRewindSourceBusy)
	require.Nil(t, got)
	require.Equal(t, 0, msgs.deleteFromCalls)
}

func TestRewindBackgroundWorkElsewhereIsNotBusy(t *testing.T) {
	svc, _ := newRewindFixture(t, twoTurns())
	svc.activity = liveActivityRegistry(t,
		interfaces.SessionRef{TenantID: 1, SessionID: "other"},
		interfaces.SessionRef{TenantID: 2, SessionID: "src"},
	)

	got, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-2")

	require.NoError(t, err)
	require.Equal(t, 2, got.DeletedMessages)
}

func TestRewindBackgroundLookupFailureIsAnError(t *testing.T) {
	svc, msgs := newRewindFixture(t, twoTurns())
	svc.activity = failingActivityRegistry{err: errors.New("redis down")}

	_, err := svc.Rewind(context.Background(), 1, "u1", "src", "u-2")

	require.Error(t, err)
	require.NotErrorIs(t, err, ErrRewindSourceBusy)
	require.Equal(t, 0, msgs.deleteFromCalls)
}
