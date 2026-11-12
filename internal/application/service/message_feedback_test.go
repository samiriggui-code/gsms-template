package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type feedbackMessages struct {
	interfaces.MessageService
	rows []*types.Message
}

func (f *feedbackMessages) GetMessage(_ context.Context, sessionID, id string) (*types.Message, error) {
	for _, m := range f.rows {
		if m.ID == id && m.SessionID == sessionID {
			return m, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *feedbackMessages) GetMessagesBySessionBeforeTime(
	_ context.Context, sessionID string, before time.Time, _ int,
) ([]*types.Message, error) {
	var out []*types.Message
	for i := len(f.rows) - 1; i >= 0; i-- {
		if m := f.rows[i]; m.SessionID == sessionID && m.CreatedAt.Before(before) {
			out = append(out, m)
		}
	}
	return out, nil
}

type feedbackKnowledge struct {
	interfaces.KnowledgeService
	kbID    string
	payload *types.FAQEntryPayload
}

func (f *feedbackKnowledge) CreateFAQEntry(
	_ context.Context, kbID string, p *types.FAQEntryPayload,
) (*types.FAQEntry, error) {
	if kbID != "faq-1" {
		return nil, errors.New("not a FAQ knowledge base")
	}
	f.kbID, f.payload = kbID, p
	return &types.FAQEntry{}, nil
}

type feedbackFixture struct {
	svc       *MessageFeedbackService
	db        *gorm.DB
	knowledge *feedbackKnowledge
	alice     context.Context
	bob       context.Context
}

func newFeedbackFixture(t *testing.T) *feedbackFixture {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "feedback.db")+"?_busy_timeout=5000"),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	raw, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = raw.Close() })
	require.NoError(t, db.AutoMigrate(&types.MessageFeedback{}, &types.EvalSet{}, &types.EvalCase{}))
	t0 := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
	msgs := &feedbackMessages{rows: []*types.Message{
		{ID: "q-1", SessionID: "s-1", Role: "user", Content: "Quel est le délai de rétractation ?", CreatedAt: t0},
		{
			ID: "a-1", SessionID: "s-1", Role: "assistant", AgentID: "agent-1", CreatedAt: t0.Add(time.Second),
			Content: "Le délai est de 14 jours.",
			KnowledgeReferences: types.References{
				{KnowledgeTitle: "Conditions générales de vente"},
				{KnowledgeTitle: "conditions générales de vente"},
				{KnowledgeFilename: "tarifs.pdf"},
			},
		},
	}}
	f := &feedbackFixture{db: db, knowledge: &feedbackKnowledge{}}
	f.svc = NewMessageFeedbackService(db, msgs, f.knowledge)
	base := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(7))
	f.alice = context.WithValue(base, types.UserIDContextKey, "alice")
	f.bob = context.WithValue(base, types.UserIDContextKey, "bob")
	return f
}

func TestFeedbackRateCopiesTheContextAndUpsertsPerUser(t *testing.T) {
	f := newFeedbackFixture(t)
	fb, err := f.svc.Rate(f.alice, "s-1", "a-1", &FeedbackInput{Rating: types.FeedbackUp})
	require.NoError(t, err)
	require.Equal(t, "Quel est le délai de rétractation ?", fb.Question)
	require.Equal(t, "Le délai est de 14 jours.", fb.Answer)
	require.Equal(t, types.StringArray{"Conditions générales de vente", "tarifs.pdf"}, fb.Sources)
	require.Equal(t, "agent-1", fb.AgentID)
	require.Equal(t, types.FeedbackStatusNew, fb.Status)

	// Alice changes her mind: same row, back to review.
	_, err = f.svc.SetStatus(f.alice, 7, fb.ID, types.FeedbackStatusDismissed)
	require.NoError(t, err)
	again, err := f.svc.Rate(f.alice, "s-1", "a-1", &FeedbackInput{
		Rating: types.FeedbackDown, Comment: " faux ", CorrectedAnswer: "14 jours calendaires.",
	})
	require.NoError(t, err)
	require.Equal(t, fb.ID, again.ID)
	require.Equal(t, "faux", again.Comment)
	require.Equal(t, types.FeedbackStatusNew, again.Status)

	_, err = f.svc.Rate(f.bob, "s-1", "a-1", &FeedbackInput{Rating: types.FeedbackUp})
	require.NoError(t, err)

	mine, err := f.svc.MineInSession(f.alice, "s-1")
	require.NoError(t, err)
	require.Len(t, mine, 1)
	require.Equal(t, types.FeedbackDown, mine[0].Rating)

	page, err := f.svc.List(context.Background(), 7, FeedbackFilter{})
	require.NoError(t, err)
	require.EqualValues(t, 2, page.Total)
	require.Equal(t, types.FeedbackSummary{Up: 1, Down: 1, ToReview: 2}, page.Summary)
	down, err := f.svc.List(context.Background(), 7, FeedbackFilter{Rating: types.FeedbackDown})
	require.NoError(t, err)
	require.EqualValues(t, 1, down.Total)
	other, err := f.svc.List(context.Background(), 8, FeedbackFilter{})
	require.NoError(t, err)
	require.Zero(t, other.Total, "another workspace sees nothing")

	require.NoError(t, f.svc.Remove(f.bob, "s-1", "a-1"))
	page, err = f.svc.List(context.Background(), 7, FeedbackFilter{})
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
}

func TestFeedbackRateRejectsBadInput(t *testing.T) {
	f := newFeedbackFixture(t)
	_, err := f.svc.Rate(f.alice, "s-1", "a-1", &FeedbackInput{Rating: 3})
	require.ErrorIs(t, err, ErrFeedbackInvalid)
	_, err = f.svc.Rate(f.alice, "s-1", "q-1", &FeedbackInput{Rating: types.FeedbackUp})
	require.ErrorIs(t, err, ErrFeedbackInvalid, "a question cannot be rated")
	_, err = f.svc.Rate(f.alice, "s-2", "a-1", &FeedbackInput{Rating: types.FeedbackUp})
	require.ErrorIs(t, err, gorm.ErrRecordNotFound, "the message must belong to the conversation")
	_, err = f.svc.SetStatus(f.alice, 7, "missing", types.FeedbackStatusDismissed)
	require.ErrorIs(t, err, ErrFeedbackNotFound)
}

func TestFeedbackAddToEvalUsesTheCorrection(t *testing.T) {
	f := newFeedbackFixture(t)
	require.NoError(t, f.db.Create(&types.EvalSet{ID: "set-1", TenantID: 7, Name: "CGV"}).Error)
	require.NoError(t, f.db.Create(&types.EvalSet{ID: "set-x", TenantID: 8, Name: "Autre"}).Error)
	fb, err := f.svc.Rate(f.alice, "s-1", "a-1", &FeedbackInput{
		Rating: types.FeedbackDown, CorrectedAnswer: "14 jours calendaires.",
	})
	require.NoError(t, err)

	_, err = f.svc.AddToEval(context.Background(), 7, fb.ID, &FeedbackPromotion{SetID: "set-x"})
	require.ErrorIs(t, err, ErrEvalSetNotFound, "a test set of another workspace is refused")

	out, err := f.svc.AddToEval(context.Background(), 7, fb.ID, &FeedbackPromotion{SetID: "set-1"})
	require.NoError(t, err)
	require.Equal(t, types.FeedbackStatusEval, out.Status)
	require.Equal(t, "set-1", out.EvalSetID)
	var cases []types.EvalCase
	require.NoError(t, f.db.Where("set_id = ?", "set-1").Find(&cases).Error)
	require.Len(t, cases, 1)
	require.Equal(t, "Quel est le délai de rétractation ?", cases[0].Question)
	require.Equal(t, "14 jours calendaires.", cases[0].ExpectedAnswer)
	require.Empty(t, cases[0].ExpectedSources, "a wrong answer's sources are not expected")
}

func TestFeedbackAddToFAQ(t *testing.T) {
	f := newFeedbackFixture(t)
	down, err := f.svc.Rate(f.alice, "s-1", "a-1", &FeedbackInput{Rating: types.FeedbackDown})
	require.NoError(t, err)
	_, err = f.svc.AddToFAQ(context.Background(), 7, down.ID, &FeedbackPromotion{BaseID: "faq-1"})
	require.ErrorIs(t, err, ErrFeedbackInvalid, "a wrong answer without correction has no answer to add")

	up, err := f.svc.Rate(f.bob, "s-1", "a-1", &FeedbackInput{Rating: types.FeedbackUp})
	require.NoError(t, err)
	_, err = f.svc.AddToFAQ(context.Background(), 7, up.ID, &FeedbackPromotion{})
	require.ErrorIs(t, err, ErrFeedbackInvalid)
	out, err := f.svc.AddToFAQ(context.Background(), 7, up.ID, &FeedbackPromotion{BaseID: "faq-1"})
	require.NoError(t, err)
	require.Equal(t, types.FeedbackStatusFAQ, out.Status)
	require.Equal(t, "faq-1", out.FAQBaseID)
	require.Equal(t, "Quel est le délai de rétractation ?", f.knowledge.payload.StandardQuestion)
	require.Equal(t, []string{"Le délai est de 14 jours."}, f.knowledge.payload.Answers)
}
