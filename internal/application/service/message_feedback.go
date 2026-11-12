package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Errors the feedback handler maps to HTTP statuses.
var (
	ErrFeedbackNotFound = errors.New("feedback not found")
	ErrFeedbackInvalid  = errors.New("invalid feedback")
)

// maxFeedbackSources bounds the sources copied from an answer.
const maxFeedbackSources = types.MaxEvalExpectedSources

// FeedbackInput is what a user sends when rating an answer.
type FeedbackInput struct {
	Rating          int    `json:"rating"`
	Comment         string `json:"comment"`
	CorrectedAnswer string `json:"corrected_answer"`
}

// FeedbackFilter narrows the review list.
type FeedbackFilter struct {
	Rating   int    // 0 for both
	Status   string // "" for all
	AgentID  string
	Page     int
	PageSize int
}

// FeedbackPage is one page of the review list.
type FeedbackPage struct {
	Items   []*types.MessageFeedback `json:"items"`
	Total   int64                    `json:"total"`
	Summary types.FeedbackSummary    `json:"summary"`
}

// FeedbackPromotion is what an admin sends to turn a feedback into a test
// question or a FAQ entry. Answer overrides the corrected answer.
type FeedbackPromotion struct {
	SetID  string `json:"set_id"`
	BaseID string `json:"knowledge_base_id"`
	Answer string `json:"answer"`
}

// MessageFeedbackService records thumbs up and down on answers and lets an
// admin turn them into test questions or FAQ entries, so what users report
// feeds the evaluations and the knowledge base.
type MessageFeedbackService struct {
	db        *gorm.DB
	messages  interfaces.MessageService
	knowledge interfaces.KnowledgeService
	now       func() time.Time
}

// NewMessageFeedbackService builds the service.
func NewMessageFeedbackService(
	db *gorm.DB, messages interfaces.MessageService, knowledge interfaces.KnowledgeService,
) *MessageFeedbackService {
	return &MessageFeedbackService{db: db, messages: messages, knowledge: knowledge, now: time.Now}
}

func (in *FeedbackInput) validate() error {
	in.Comment = strings.TrimSpace(in.Comment)
	in.CorrectedAnswer = strings.TrimSpace(in.CorrectedAnswer)
	if in.Rating != types.FeedbackUp && in.Rating != types.FeedbackDown {
		return fmt.Errorf("%w: rating must be 1 or -1", ErrFeedbackInvalid)
	}
	if len([]rune(in.Comment)) > types.MaxFeedbackCommentRunes {
		return fmt.Errorf("%w: the comment is limited to %d characters", ErrFeedbackInvalid,
			types.MaxFeedbackCommentRunes)
	}
	if len([]rune(in.CorrectedAnswer)) > types.MaxFeedbackAnswerRunes {
		return fmt.Errorf("%w: the corrected answer is limited to %d characters", ErrFeedbackInvalid,
			types.MaxFeedbackAnswerRunes)
	}
	return nil
}

// Rate records or replaces the caller's rating of an assistant answer. The
// message service checks the caller may read the conversation.
func (s *MessageFeedbackService) Rate(
	ctx context.Context, sessionID, messageID string, in *FeedbackInput,
) (*types.MessageFeedback, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}
	tenantID, ok := types.TenantIDFromContext(ctx)
	if !ok || tenantID == 0 {
		return nil, fmt.Errorf("%w: no workspace", ErrFeedbackInvalid)
	}
	userID, _ := types.UserIDFromContext(ctx)
	msg, err := s.messages.GetMessage(ctx, sessionID, messageID)
	if err != nil {
		return nil, err
	}
	if msg == nil || msg.Role != "assistant" {
		return nil, fmt.Errorf("%w: only an answer can be rated", ErrFeedbackInvalid)
	}
	now := s.now()
	var existing types.MessageFeedback
	err = s.db.WithContext(ctx).Where("tenant_id = ? AND message_id = ? AND user_id = ?", tenantID, messageID, userID).
		Limit(1).Find(&existing).Error
	if err != nil {
		return nil, err
	}
	if existing.ID != "" {
		updates := map[string]any{
			"rating": in.Rating, "comment": in.Comment, "corrected_answer": in.CorrectedAnswer, "updated_at": now,
		}
		// A changed opinion goes back to the review queue.
		if existing.Rating != in.Rating || existing.CorrectedAnswer != in.CorrectedAnswer {
			updates["status"] = types.FeedbackStatusNew
		}
		if err := s.db.WithContext(ctx).Model(&types.MessageFeedback{}).Where("id = ?", existing.ID).
			Updates(updates).Error; err != nil {
			return nil, err
		}
		return s.get(ctx, tenantID, existing.ID)
	}
	fb := &types.MessageFeedback{
		ID: uuid.NewString(), TenantID: tenantID, SessionID: sessionID, MessageID: messageID, UserID: userID,
		AgentID: msg.AgentID, Rating: in.Rating, Comment: in.Comment, CorrectedAnswer: in.CorrectedAnswer,
		Question: s.questionBefore(ctx, sessionID, msg), Answer: msg.Content, Sources: answerSources(msg),
		Status: types.FeedbackStatusNew, CreatedAt: now, UpdatedAt: now,
	}
	fb.ClipFeedbackCopies()
	if err := s.db.WithContext(ctx).Create(fb).Error; err != nil {
		return nil, err
	}
	return fb, nil
}

// questionBefore returns the user message the answer replies to.
func (s *MessageFeedbackService) questionBefore(ctx context.Context, sessionID string, msg *types.Message) string {
	earlier, err := s.messages.GetMessagesBySessionBeforeTime(ctx, sessionID, msg.CreatedAt, 10)
	if err != nil {
		return ""
	}
	var best *types.Message
	for _, m := range earlier {
		if m == nil || m.Role != "user" || m.ID == msg.ID {
			continue
		}
		if best == nil || m.CreatedAt.After(best.CreatedAt) {
			best = m
		}
	}
	if best == nil {
		return ""
	}
	return best.Content
}

// answerSources lists the documents an answer cited, by title.
func answerSources(msg *types.Message) types.StringArray {
	out := types.StringArray{}
	seen := map[string]bool{}
	for _, ref := range msg.KnowledgeReferences {
		if ref == nil {
			continue
		}
		label := strings.TrimSpace(ref.KnowledgeTitle)
		if label == "" {
			label = strings.TrimSpace(ref.KnowledgeFilename)
		}
		if label == "" || seen[strings.ToLower(label)] {
			continue
		}
		seen[strings.ToLower(label)] = true
		out = append(out, label)
		if len(out) >= maxFeedbackSources {
			break
		}
	}
	return out
}

// Remove deletes the caller's rating of an answer.
func (s *MessageFeedbackService) Remove(ctx context.Context, sessionID, messageID string) error {
	tenantID, _ := types.TenantIDFromContext(ctx)
	userID, _ := types.UserIDFromContext(ctx)
	if _, err := s.messages.GetMessage(ctx, sessionID, messageID); err != nil {
		return err
	}
	return s.db.WithContext(ctx).
		Where("tenant_id = ? AND message_id = ? AND user_id = ?", tenantID, messageID, userID).
		Delete(&types.MessageFeedback{}).Error
}

// MineInSession returns the caller's ratings in a conversation, by message.
func (s *MessageFeedbackService) MineInSession(
	ctx context.Context, sessionID string,
) ([]*types.MessageFeedback, error) {
	tenantID, _ := types.TenantIDFromContext(ctx)
	userID, _ := types.UserIDFromContext(ctx)
	var out []*types.MessageFeedback
	err := s.db.WithContext(ctx).
		Select("id", "message_id", "rating", "comment", "corrected_answer").
		Where("tenant_id = ? AND session_id = ? AND user_id = ?", tenantID, sessionID, userID).
		Find(&out).Error
	return out, err
}

// List returns the workspace's feedback, newest first, with its counts.
func (s *MessageFeedbackService) List(ctx context.Context, tenantID uint64, f FeedbackFilter) (*FeedbackPage, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
	base := func() *gorm.DB {
		q := s.db.WithContext(ctx).Model(&types.MessageFeedback{}).Where("tenant_id = ?", tenantID)
		if f.AgentID != "" {
			q = q.Where("agent_id = ?", f.AgentID)
		}
		return q
	}
	page := &FeedbackPage{Items: []*types.MessageFeedback{}}
	if err := base().Where("rating = ?", types.FeedbackUp).Count(&page.Summary.Up).Error; err != nil {
		return nil, err
	}
	if err := base().Where("rating = ?", types.FeedbackDown).Count(&page.Summary.Down).Error; err != nil {
		return nil, err
	}
	if err := base().Where("status = ?", types.FeedbackStatusNew).Count(&page.Summary.ToReview).Error; err != nil {
		return nil, err
	}
	q := base()
	if f.Rating == types.FeedbackUp || f.Rating == types.FeedbackDown {
		q = q.Where("rating = ?", f.Rating)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if err := q.Count(&page.Total).Error; err != nil {
		return nil, err
	}
	if err := q.Order("updated_at DESC").Offset((f.Page - 1) * f.PageSize).Limit(f.PageSize).
		Find(&page.Items).Error; err != nil {
		return nil, err
	}
	return page, nil
}

func (s *MessageFeedbackService) get(ctx context.Context, tenantID uint64, id string) (*types.MessageFeedback, error) {
	var fb types.MessageFeedback
	err := s.db.WithContext(ctx).Where("id = ? AND tenant_id = ?", id, tenantID).First(&fb).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrFeedbackNotFound
	}
	if err != nil {
		return nil, err
	}
	return &fb, nil
}

// referenceAnswer is the answer a promotion records: the admin's text, else
// the user's correction, else the answer itself when it was rated good.
func referenceAnswer(fb *types.MessageFeedback, override string) string {
	if a := strings.TrimSpace(override); a != "" {
		return a
	}
	if fb.CorrectedAnswer != "" {
		return fb.CorrectedAnswer
	}
	if fb.Rating == types.FeedbackUp {
		return fb.Answer
	}
	return ""
}

// AddToEval appends the feedback's question to a test set. The expected
// answer is the reference answer, cut to the test set limit; the expected
// sources are those of a good answer.
func (s *MessageFeedbackService) AddToEval(
	ctx context.Context, tenantID uint64, id string, p *FeedbackPromotion,
) (*types.MessageFeedback, error) {
	fb, err := s.get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(fb.Question) == "" {
		return nil, fmt.Errorf("%w: the question of this answer is unknown", ErrFeedbackInvalid)
	}
	answer := referenceAnswer(fb, p.Answer)
	if len([]rune(answer)) > types.MaxEvalExpectedAnswerRunes {
		if strings.TrimSpace(p.Answer) != "" {
			return nil, fmt.Errorf("%w: the expected answer is limited to %d characters", ErrFeedbackInvalid,
				types.MaxEvalExpectedAnswerRunes)
		}
		answer = types.ClipRunes(answer, types.MaxEvalExpectedAnswerRunes)
	}
	sources := types.StringArray{}
	if fb.Rating == types.FeedbackUp {
		sources = append(sources, fb.Sources...)
	}
	now := s.now()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var set types.EvalSet
		err := tx.Where("id = ? AND tenant_id = ?", strings.TrimSpace(p.SetID), tenantID).First(&set).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEvalSetNotFound
		}
		if err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&types.EvalCase{}).Where("set_id = ?", set.ID).Count(&count).Error; err != nil {
			return err
		}
		if count >= types.MaxEvalCases {
			return fmt.Errorf("%w: this test set already has %d questions", ErrFeedbackInvalid, types.MaxEvalCases)
		}
		c := &types.EvalCase{
			ID: uuid.NewString(), SetID: set.ID, TenantID: tenantID, Position: int(count),
			Question: types.ClipRunes(fb.Question, types.MaxEvalQuestionRunes), ExpectedAnswer: answer,
			ExpectedSources: sources, CreatedAt: now,
		}
		c.Normalize()
		if err := tx.Create(c).Error; err != nil {
			return err
		}
		if err := tx.Model(&types.EvalSet{}).Where("id = ?", set.ID).Update("updated_at", now).Error; err != nil {
			return err
		}
		return tx.Model(&types.MessageFeedback{}).Where("id = ?", fb.ID).Updates(map[string]any{
			"status": types.FeedbackStatusEval, "eval_set_id": set.ID, "updated_at": now,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.get(ctx, tenantID, id)
}

// AddToFAQ creates a FAQ entry from the feedback's question and reference
// answer in a FAQ knowledge base. The knowledge service checks the base.
func (s *MessageFeedbackService) AddToFAQ(
	ctx context.Context, tenantID uint64, id string, p *FeedbackPromotion,
) (*types.MessageFeedback, error) {
	fb, err := s.get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(fb.Question) == "" {
		return nil, fmt.Errorf("%w: the question of this answer is unknown", ErrFeedbackInvalid)
	}
	answer := referenceAnswer(fb, p.Answer)
	if answer == "" {
		return nil, fmt.Errorf("%w: write the right answer before adding it to a FAQ", ErrFeedbackInvalid)
	}
	baseID := strings.TrimSpace(p.BaseID)
	if baseID == "" {
		return nil, fmt.Errorf("%w: choose a FAQ knowledge base", ErrFeedbackInvalid)
	}
	if s.knowledge == nil {
		return nil, fmt.Errorf("%w: FAQ knowledge bases are not available", ErrFeedbackInvalid)
	}
	if _, err := s.knowledge.CreateFAQEntry(ctx, baseID, &types.FAQEntryPayload{
		StandardQuestion: fb.Question, SimilarQuestions: []string{}, NegativeQuestions: []string{},
		Answers: []string{answer},
	}); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&types.MessageFeedback{}).Where("id = ?", fb.ID).
		Updates(map[string]any{
			"status": types.FeedbackStatusFAQ, "faq_base_id": baseID, "updated_at": s.now(),
		}).Error; err != nil {
		return nil, err
	}
	return s.get(ctx, tenantID, id)
}

// SetStatus marks a feedback as dismissed, or back to review.
func (s *MessageFeedbackService) SetStatus(
	ctx context.Context, tenantID uint64, id, status string,
) (*types.MessageFeedback, error) {
	if status != types.FeedbackStatusDismissed && status != types.FeedbackStatusNew {
		return nil, fmt.Errorf("%w: unknown status", ErrFeedbackInvalid)
	}
	if _, err := s.get(ctx, tenantID, id); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&types.MessageFeedback{}).Where("id = ? AND tenant_id = ?", id, tenantID).
		Updates(map[string]any{"status": status, "updated_at": s.now()}).Error; err != nil {
		return nil, err
	}
	return s.get(ctx, tenantID, id)
}
