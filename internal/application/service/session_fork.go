// Package service - session fork.
//
// Fork copies a session's history through a chosen user or assistant message
// into a brand new session. The operation is synchronous and only writes the
// database.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ForkDegradeReason is kept in the API response for compatibility. Forks no
// longer carry any workspace state, so it is always empty.
type ForkDegradeReason string

var (
	// ErrForkSourceBusy reports that the fork point is an answer still being
	// written. HTTP 409.
	ErrForkSourceBusy = errors.New("session fork: source session has an active turn")

	// ErrForkSessionNotFound covers a missing session and a session the caller
	// does not own. Both map to HTTP 404 so ownership is not enumerable.
	ErrForkSessionNotFound = errors.New("session fork: source session not found")

	// ErrForkMessageNotFound covers a missing message and a message that
	// belongs to a different session. HTTP 404.
	ErrForkMessageNotFound = errors.New("session fork: fork point message not found")

	// ErrForkMessageNotUser is returned when the fork point exists but is
	// neither a user nor an assistant message. HTTP 400.
	ErrForkMessageNotUser = errors.New("session fork: fork point must be a user or assistant message")
)

// forkPersistTimeout bounds the history copy. The work is detached from the
// incoming request cancel so a client abort cannot leave a half-reported fork.
const forkPersistTimeout = 2 * time.Minute

func isForkNotFound(err error) bool {
	return errors.Is(err, apperrors.ErrSessionNotFound) || errors.Is(err, gorm.ErrRecordNotFound)
}

// ForkResult is what the HTTP layer renders.
type ForkResult struct {
	SessionID string            `json:"session_id"`
	Degraded  bool              `json:"degraded"`
	Reason    ForkDegradeReason `json:"reason,omitempty"`
}

type forkSessionStore interface {
	GetByID(ctx context.Context, tenantID uint64, id string) (*types.Session, error)
	// CreateForked persists the new session and the copied messages in one
	// transaction. Copied messages arrive with fresh IDs already assigned and
	// SessionID pointing at the new session.
	CreateForked(ctx context.Context, session *types.Session, messages []*types.Message) error
}

type forkMessageStore interface {
	GetMessage(ctx context.Context, sessionID, messageID string) (*types.Message, error)
	ListMessagesBySessionUpTo(
		ctx context.Context, sessionID string, boundary time.Time, boundaryID string,
	) ([]*types.Message, error)
}

// SessionForkService implements fork.
type SessionForkService struct {
	sessions forkSessionStore
	messages forkMessageStore
}

// NewSessionForkService wires the service.
func NewSessionForkService(sessions forkSessionStore, messages forkMessageStore) *SessionForkService {
	return &SessionForkService{sessions: sessions, messages: messages}
}

// NewSessionForkServiceFromRepos is the DI-friendly constructor. The
// repository interfaces satisfy the narrow ports structurally.
func NewSessionForkServiceFromRepos(
	sessions interfaces.SessionRepository,
	messages interfaces.MessageRepository,
) *SessionForkService {
	return NewSessionForkService(sessions, messages)
}

// Fork branches sourceSessionID at messageID.
func (s *SessionForkService) Fork(
	ctx context.Context,
	tenantID uint64,
	userID string,
	sourceSessionID string,
	messageID string,
	title string,
) (*ForkResult, error) {
	source, err := s.sessions.GetByID(ctx, tenantID, sourceSessionID)
	if err != nil {
		if isForkNotFound(err) {
			return nil, ErrForkSessionNotFound
		}
		return nil, fmt.Errorf("session fork: load source session: %w", err)
	}
	if source == nil {
		return nil, ErrForkSessionNotFound
	}
	// Fork is a write. Empty user_id rows are tenant-level channel/legacy
	// sessions: list/read scope still surfaces them, but copying history into
	// a new session requires an exact owner match. Skipping that when UserID
	// is empty would let any same-tenant caller fork the row.
	if userID == "" || source.UserID != userID {
		return nil, ErrForkSessionNotFound
	}

	forkPoint, err := s.messages.GetMessage(ctx, sourceSessionID, messageID)
	if err != nil {
		if isForkNotFound(err) {
			return nil, ErrForkMessageNotFound
		}
		return nil, fmt.Errorf("session fork: load fork point: %w", err)
	}
	if forkPoint == nil {
		return nil, ErrForkMessageNotFound
	}
	if forkPoint.Role != "user" && forkPoint.Role != "assistant" {
		return nil, ErrForkMessageNotUser
	}
	// An unfinished assistant answer is still the live turn.
	if forkPoint.Role == "assistant" && !forkPoint.IsCompleted {
		return nil, ErrForkSourceBusy
	}

	workCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), forkPersistTimeout)
	defer cancel()

	history, err := s.loadForkHistory(ctx, sourceSessionID, forkPoint)
	if err != nil {
		return nil, err
	}

	newSession := &types.Session{
		ID:                  uuid.New().String(),
		TenantID:            source.TenantID,
		Kind:                source.Kind,
		UserID:              source.UserID,
		OwnerAuthSource:     source.OwnerAuthSource,
		Title:               forkTitle(title, source.Title),
		Description:         source.Description,
		LastRequestState:    source.LastRequestState,
		ParentSessionID:     source.ID,
		ForkedFromMessageID: forkPoint.ID,
	}

	copied := copyMessagesInto(newSession.ID, history)
	if err := s.sessions.CreateForked(workCtx, newSession, copied); err != nil {
		return nil, fmt.Errorf("session fork: persist forked session: %w", err)
	}

	logger.Infof(ctx, "[SessionFork] source=%s fork_point=%s new=%s messages=%d",
		sourceSessionID, forkPoint.ID, newSession.ID, len(copied))

	return &ForkResult{SessionID: newSession.ID}, nil
}

// loadForkHistory lists the source's messages through the fork point.
func (s *SessionForkService) loadForkHistory(
	ctx context.Context, sourceSessionID string, forkPoint *types.Message,
) ([]*types.Message, error) {
	history, err := s.messages.ListMessagesBySessionUpTo(ctx, sourceSessionID, forkPoint.CreatedAt, forkPoint.ID)
	if err != nil {
		return nil, fmt.Errorf("session fork: load history: %w", err)
	}
	return historyThroughForkPoint(history, forkPoint), nil
}

// historyThroughForkPoint is exclusive of a user fork point (the client
// prefills that question) and inclusive of an assistant fork point (the
// branch continues after that answer).
func historyThroughForkPoint(listed []*types.Message, forkPoint *types.Message) []*types.Message {
	if forkPoint == nil || forkPoint.Role != "assistant" {
		return listed
	}
	out := make([]*types.Message, 0, len(listed)+1)
	out = append(out, listed...)
	return append(out, forkPoint)
}

// copyMessagesInto clones history into the new session.
//
// Every copy gets a fresh primary key but keeps its original CreatedAt so the
// branch reads with the same timeline as its parent. RequestIDs are remapped
// per original value so a user/assistant pair stays paired inside the fork
// without colliding with the parent in search partner lookups.
//
// Copies deliberately keep their Artifacts and Attachments. CreateForked
// writes the copied artifact rows (same storage URLs) under the new message
// IDs, so the forked session's 产物 tab can list and download the same files. Attachment storage handles live in
// temporary_documents (still scoped to the parent session) and are resolved
// by ID at preview and staging time when the copied messages reference them.
func copyMessagesInto(newSessionID string, history []*types.Message) []*types.Message {
	copies := make([]*types.Message, 0, len(history))
	requestIDs := make(map[string]string, len(history))
	for _, src := range history {
		clone := *src
		clone.ID = uuid.New().String()
		clone.SessionID = newSessionID
		// The parent already indexed these into the chat-history knowledge
		// base. Clearing the link stops the copy from being re-indexed, which
		// would both duplicate retrieval hits and burn embedding quota.
		clone.KnowledgeID = ""
		if src.RequestID != "" {
			mapped, ok := requestIDs[src.RequestID]
			if !ok {
				mapped = uuid.New().String()
				requestIDs[src.RequestID] = mapped
			}
			clone.RequestID = mapped
		}
		copies = append(copies, &clone)
	}
	return copies
}

func forkTitle(requested, sourceTitle string) string {
	if requested != "" {
		return requested
	}
	return sourceTitle + " (branche)"
}
