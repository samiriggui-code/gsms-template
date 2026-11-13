package service

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/types"
)

type fakeSessionStore struct {
	source         *types.Session
	created        *types.Session
	copiedMessages []*types.Message
	copiedOrigIDs  []string
	origIDsFrom    *fakeMessageStore
	getErr         error
	createErr      error
}

func newFakeSessionStore(src *types.Session) *fakeSessionStore {
	return &fakeSessionStore{source: src}
}

func (f *fakeSessionStore) GetByID(_ context.Context, tenantID uint64, id string) (*types.Session, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.source == nil || f.source.ID != id || f.source.TenantID != tenantID {
		return nil, nil
	}
	return f.source, nil
}

func (f *fakeSessionStore) CreateForked(ctx context.Context, session *types.Session, messages []*types.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.createErr != nil {
		return f.createErr
	}
	f.created = session
	f.copiedMessages = append([]*types.Message(nil), messages...)
	// Copies already have fresh IDs; original IDs come from the listing the
	// service used as the copy source.
	if f.origIDsFrom != nil {
		f.copiedOrigIDs = append([]string(nil), f.origIDsFrom.lastListedIDs...)
	}
	return nil
}

func (f *fakeSessionStore) copiedFromIDs() []string {
	return f.copiedOrigIDs
}

// fakeMessageStore is the narrow message port fork and rewind need.
type fakeMessageStore struct {
	messages            []*types.Message
	lastListedIDs       []string
	deleteFromCalls     int
	lastDeleteInclusive *bool
	deleteFromErr       error
	deleteFromFailTimes int
	tombstoned          []types.ArtifactRef
	liveArtifacts       []types.MessageArtifactRecord
}

func newFakeMessageStore(messages []*types.Message) *fakeMessageStore {
	return &fakeMessageStore{messages: messages}
}

func sortMessages(out []*types.Message) {
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
}

func (f *fakeMessageStore) GetMessage(_ context.Context, sessionID, messageID string) (*types.Message, error) {
	for _, m := range f.messages {
		if m != nil && m.SessionID == sessionID && m.ID == messageID {
			return m, nil
		}
	}
	return nil, nil
}

func (f *fakeMessageStore) sessionMessages(sessionID string) []*types.Message {
	var out []*types.Message
	for _, m := range f.messages {
		if m != nil && m.SessionID == sessionID {
			out = append(out, m)
		}
	}
	sortMessages(out)
	return out
}

func (f *fakeMessageStore) ListMessagesBySessionUpTo(
	_ context.Context, sessionID string, boundary time.Time, boundaryID string,
) ([]*types.Message, error) {
	var out []*types.Message
	for _, m := range f.sessionMessages(sessionID) {
		if m.CreatedAt.Before(boundary) || (m.CreatedAt.Equal(boundary) && m.ID < boundaryID) {
			out = append(out, m)
		}
	}
	f.lastListedIDs = make([]string, 0, len(out))
	for _, m := range out {
		f.lastListedIDs = append(f.lastListedIDs, m.ID)
	}
	return out, nil
}

func (f *fakeMessageStore) DeleteMessagesFrom(
	ctx context.Context, sessionID string, boundary time.Time, boundaryID string, inclusive bool,
) ([]*types.Message, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.deleteFromCalls++
	inc := inclusive
	f.lastDeleteInclusive = &inc
	if f.deleteFromErr != nil {
		return nil, f.deleteFromErr
	}
	if f.deleteFromFailTimes > 0 {
		f.deleteFromFailTimes--
		return nil, errors.New("delete messages: temporary failure")
	}
	var deleted, kept []*types.Message
	for _, m := range f.messages {
		if m == nil {
			continue
		}
		if m.SessionID != sessionID {
			kept = append(kept, m)
			continue
		}
		after := m.CreatedAt.After(boundary) || (m.CreatedAt.Equal(boundary) && m.ID > boundaryID)
		atBoundary := m.CreatedAt.Equal(boundary) && m.ID == boundaryID
		if after || (inclusive && atBoundary) {
			deleted = append(deleted, m)
			for i, art := range m.Artifacts {
				if art.DeletedAt != nil {
					continue
				}
				f.liveArtifacts = append(f.liveArtifacts, types.MessageArtifactRecord{
					SessionID: sessionID, MessageID: m.ID, Position: i, URL: art.URL, FileName: art.FileName,
				})
			}
			continue
		}
		kept = append(kept, m)
	}
	sortMessages(deleted)
	f.messages = kept
	return deleted, nil
}

func (f *fakeMessageStore) GetRecentMessagesBySession(
	_ context.Context, sessionID string, limit int,
) ([]*types.Message, error) {
	all := f.sessionMessages(sessionID)
	if limit <= 0 || len(all) <= limit {
		return all, nil
	}
	return all[len(all)-limit:], nil
}

func (f *fakeMessageStore) SessionHasIncompleteAssistant(_ context.Context, sessionID string) (bool, error) {
	for _, m := range f.messages {
		if m != nil && m.SessionID == sessionID && m.Role == "assistant" && !m.IsCompleted {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeMessageStore) ListLiveArtifactsByMessageIDs(
	_ context.Context, sessionID string, messageIDs []string,
) ([]types.MessageArtifactRecord, error) {
	want := make(map[string]struct{}, len(messageIDs))
	for _, id := range messageIDs {
		want[id] = struct{}{}
	}
	var out []types.MessageArtifactRecord
	for _, row := range f.liveArtifacts {
		if _, ok := want[row.MessageID]; ok && row.SessionID == sessionID {
			out = append(out, row)
		}
	}
	return out, nil
}

func (f *fakeMessageStore) SoftDeleteSessionArtifacts(
	_ context.Context, _ string, refs []types.ArtifactRef, _ time.Time,
) ([]types.ArtifactRef, error) {
	f.tombstoned = append(f.tombstoned, refs...)
	return refs, nil
}

var (
	_ forkSessionStore      = (*fakeSessionStore)(nil)
	_ forkMessageStore      = (*fakeMessageStore)(nil)
	_ rewindSessionStore    = (*fakeSessionStore)(nil)
	_ rewindMessageStore    = (*fakeMessageStore)(nil)
	_ rewindArtifactJanitor = (*fakeMessageStore)(nil)
)

var forkBase = time.Date(2026, 9, 10, 9, 0, 0, 0, time.UTC)

// completedTurn is one finished question and answer in session "src".
func completedTurn(userID, assistantID string, offset time.Duration) []*types.Message {
	return []*types.Message{
		{ID: userID, SessionID: "src", Role: "user", CreatedAt: forkBase.Add(offset)},
		{
			ID: assistantID, SessionID: "src", Role: "assistant", IsCompleted: true,
			CreatedAt: forkBase.Add(offset + time.Second),
		},
	}
}

func newForkFixture(t *testing.T, messages []*types.Message) (*SessionForkService, *fakeSessionStore) {
	t.Helper()
	sessions := newFakeSessionStore(&types.Session{ID: "src", TenantID: 1, UserID: "u1", Title: "Conversation"})
	msgs := newFakeMessageStore(messages)
	sessions.origIDsFrom = msgs
	return NewSessionForkService(sessions, msgs), sessions
}

func laterUser() *types.Message {
	return &types.Message{ID: "u-msg-2", SessionID: "src", Role: "user", CreatedAt: forkBase.Add(10 * time.Second)}
}

func TestForkCopiesHistoryBeforeAUserForkPoint(t *testing.T) {
	svc, sessions := newForkFixture(t, append(completedTurn("u-msg-1", "a-msg-1", 0), laterUser()))
	sessions.source.OwnerAuthSource = "web"

	got, err := svc.Fork(context.Background(), 1, "u1", "src", "u-msg-2", "")

	require.NoError(t, err)
	require.False(t, got.Degraded)
	require.Empty(t, got.Reason)
	created := sessions.created
	require.NotNil(t, created)
	require.Equal(t, got.SessionID, created.ID)
	require.Equal(t, "src", created.ParentSessionID)
	require.Equal(t, "u-msg-2", created.ForkedFromMessageID)
	require.Equal(t, "Conversation (branche)", created.Title)
	require.Equal(t, "web", created.OwnerAuthSource)
	require.Equal(t, []string{"u-msg-1", "a-msg-1"}, sessions.copiedFromIDs())
	for _, m := range sessions.copiedMessages {
		require.NotEmpty(t, m.ID)
		require.Equal(t, created.ID, m.SessionID)
	}
}

func TestForkAtAssistantIncludesThatAnswer(t *testing.T) {
	svc, sessions := newForkFixture(t, append(completedTurn("u-msg-1", "a-msg-1", 0), laterUser()))

	_, err := svc.Fork(context.Background(), 1, "u1", "src", "a-msg-1", "")

	require.NoError(t, err)
	require.Len(t, sessions.copiedMessages, 2)
	require.Equal(t, "assistant", sessions.copiedMessages[1].Role)
}

func TestForkAtFirstUserMessageCopiesNothing(t *testing.T) {
	first := &types.Message{ID: "u-msg-1", SessionID: "src", Role: "user", CreatedAt: forkBase}
	svc, sessions := newForkFixture(t, []*types.Message{first})

	got, err := svc.Fork(context.Background(), 1, "u1", "src", "u-msg-1", "")

	require.NoError(t, err)
	require.False(t, got.Degraded)
	require.NotNil(t, sessions.created)
	require.Empty(t, sessions.copiedFromIDs())
}

func TestCopyMessagesIntoRemapsRequestIDsPerTurn(t *testing.T) {
	history := []*types.Message{
		{ID: "u1", SessionID: "src", Role: "user", RequestID: "req-a", Content: "q1"},
		{ID: "a1", SessionID: "src", Role: "assistant", RequestID: "req-a", Content: "a1", KnowledgeID: "k1"},
		{ID: "u2", SessionID: "src", Role: "user", RequestID: "req-b", Content: "q2"},
		{ID: "a2", SessionID: "src", Role: "assistant", RequestID: "req-b", Content: "a2"},
		{ID: "u3", SessionID: "src", Role: "user", Content: "no-request-id"},
	}

	copies := copyMessagesInto("fork-1", history)

	require.Len(t, copies, 5)
	require.NotEqual(t, "req-a", copies[0].RequestID)
	require.Equal(t, copies[0].RequestID, copies[1].RequestID, "same turn must still pair")
	require.NotEqual(t, copies[0].RequestID, copies[2].RequestID, "distinct turns must not share an ID")
	require.Equal(t, copies[2].RequestID, copies[3].RequestID)
	require.Empty(t, copies[4].RequestID)
	require.Equal(t, "fork-1", copies[0].SessionID)
	require.NotEqual(t, "u1", copies[0].ID)
	require.Empty(t, copies[1].KnowledgeID, "copies must not be indexed twice")
}

func TestForkCopiesArtifactsAndAttachmentsOntoNewSession(t *testing.T) {
	turn := completedTurn("u-msg-1", "a-msg-1", 0)
	turn[0].Attachments = types.MessageAttachments{{ID: "doc-1", FileName: "brief.pdf", FileType: ".pdf", FileSize: 12}}
	turn[1].Artifacts = types.MessageArtifacts{{
		URL: "local://tenant/deck", FileName: "deck.pptx", FileType: ".pptx", FileSize: 32,
	}}
	svc, sessions := newForkFixture(t, append(turn, laterUser()))

	_, err := svc.Fork(context.Background(), 1, "u1", "src", "u-msg-2", "")

	require.NoError(t, err)
	require.Len(t, sessions.copiedMessages, 2)
	require.Equal(t, turn[0].Attachments, sessions.copiedMessages[0].Attachments)
	require.Equal(t, turn[1].Artifacts, sessions.copiedMessages[1].Artifacts)
}

func TestForkUsesProvidedTitle(t *testing.T) {
	svc, sessions := newForkFixture(t, append(completedTurn("u-msg-1", "a-msg-1", 0), laterUser()))

	_, err := svc.Fork(context.Background(), 1, "u1", "src", "u-msg-2", "Ma branche")

	require.NoError(t, err)
	require.Equal(t, "Ma branche", sessions.created.Title)
}

func TestForkRejectsIncompleteAssistantAsForkPoint(t *testing.T) {
	turn := completedTurn("u-msg-1", "a-msg-1", 0)
	turn[1].IsCompleted = false
	svc, sessions := newForkFixture(t, turn)

	_, err := svc.Fork(context.Background(), 1, "u1", "src", "a-msg-1", "")

	require.ErrorIs(t, err, ErrForkSourceBusy)
	require.Nil(t, sessions.created)
}

func TestForkRejectsNonUserNonAssistantForkPoint(t *testing.T) {
	turn := append(completedTurn("u-msg-1", "a-msg-1", 0), &types.Message{
		ID: "sys-1", SessionID: "src", Role: "system", CreatedAt: forkBase.Add(2 * time.Second),
	})
	svc, _ := newForkFixture(t, turn)

	_, err := svc.Fork(context.Background(), 1, "u1", "src", "sys-1", "")

	require.ErrorIs(t, err, ErrForkMessageNotUser)
}

func TestForkRejectsCallersWhoDoNotOwnTheSession(t *testing.T) {
	for name, tc := range map[string]struct{ owner, caller string }{
		"foreign":     {"u1", "someone-else"},
		"empty owner": {"", "u1"},
		"empty both":  {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			svc, sessions := newForkFixture(t, completedTurn("u-msg-1", "a-msg-1", 0))
			sessions.source.UserID = tc.owner

			_, err := svc.Fork(context.Background(), 1, tc.caller, "src", "u-msg-1", "")

			require.ErrorIs(t, err, ErrForkSessionNotFound)
			require.Nil(t, sessions.created)
		})
	}
}

func TestForkRejectsMissingSessionAndMessage(t *testing.T) {
	svc, _ := newForkFixture(t, completedTurn("u-msg-1", "a-msg-1", 0))

	_, err := svc.Fork(context.Background(), 1, "u1", "missing", "u-msg-1", "")
	require.ErrorIs(t, err, ErrForkSessionNotFound)

	_, err = svc.Fork(context.Background(), 1, "u1", "src", "no-such-msg", "")
	require.ErrorIs(t, err, ErrForkMessageNotFound)
}

func TestForkPersistFailureIsAnError(t *testing.T) {
	svc, sessions := newForkFixture(t, append(completedTurn("u-msg-1", "a-msg-1", 0), laterUser()))
	sessions.createErr = errors.New("db down")

	_, err := svc.Fork(context.Background(), 1, "u1", "src", "u-msg-2", "")

	require.Error(t, err)
	require.Nil(t, sessions.created)
}

func TestForkFinishesAfterCallerCancels(t *testing.T) {
	svc, sessions := newForkFixture(t, append(completedTurn("u-msg-1", "a-msg-1", 0), laterUser()))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := svc.Fork(ctx, 1, "u1", "src", "u-msg-2", "")

	require.NoError(t, err)
	require.NotNil(t, sessions.created)
}
