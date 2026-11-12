package types

import (
	"strings"
	"time"
)

// Ratings a user can give an answer.
const (
	FeedbackUp   = 1
	FeedbackDown = -1
)

// Review status of a feedback in the Pilotage page.
const (
	FeedbackStatusNew       = "new"
	FeedbackStatusEval      = "eval"
	FeedbackStatusFAQ       = "faq"
	FeedbackStatusDismissed = "dismissed"
)

// Bounds of a feedback.
const (
	MaxFeedbackCommentRunes = 2000
	MaxFeedbackAnswerRunes  = MaxEvalExpectedAnswerRunes
	// Copies of the question and answer are capped so one long answer
	// cannot bloat the review list.
	maxFeedbackQuestionCopyRunes = MaxEvalQuestionRunes
	maxFeedbackAnswerCopyRunes   = 20000
)

// MessageFeedback is one user's thumbs up or down on an assistant answer,
// with an optional comment and corrected answer. The question, answer and
// sources are copied so the review keeps its context even if the
// conversation is deleted.
type MessageFeedback struct {
	ID              string      `json:"id"                gorm:"type:varchar(36);primaryKey"`
	TenantID        uint64      `json:"tenant_id"         gorm:"not null;index"`
	SessionID       string      `json:"session_id"        gorm:"type:varchar(36);not null"`
	MessageID       string      `json:"message_id"        gorm:"type:varchar(36);not null"`
	UserID          string      `json:"user_id"           gorm:"type:varchar(36);not null;default:''"`
	AgentID         string      `json:"agent_id"          gorm:"type:varchar(36);not null;default:''"`
	Rating          int         `json:"rating"            gorm:"not null"`
	Comment         string      `json:"comment"           gorm:"type:text;not null;default:''"`
	CorrectedAnswer string      `json:"corrected_answer"  gorm:"type:text;not null;default:''"`
	Question        string      `json:"question"          gorm:"type:text;not null;default:''"`
	Answer          string      `json:"answer"            gorm:"type:text;not null;default:''"`
	Sources         StringArray `json:"sources"           gorm:"type:jsonb;not null;default:'[]'"`
	Status          string      `json:"status"            gorm:"type:varchar(16);not null;default:'new'"`
	EvalSetID       string      `json:"eval_set_id"       gorm:"type:varchar(36);not null;default:''"`
	FAQBaseID       string      `json:"faq_base_id" gorm:"column:faq_base_id;type:varchar(36);not null;default:''"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

// TableName pins the table name.
func (MessageFeedback) TableName() string { return "message_feedback" }

// FeedbackSummary counts a workspace's feedback.
type FeedbackSummary struct {
	Up       int64 `json:"up"`
	Down     int64 `json:"down"`
	ToReview int64 `json:"to_review"`
}

// ClipRunes cuts s to at most n runes.
func ClipRunes(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n]))
}

// ClipFeedbackCopies caps the copied question and answer.
func (f *MessageFeedback) ClipFeedbackCopies() {
	f.Question = ClipRunes(f.Question, maxFeedbackQuestionCopyRunes)
	f.Answer = ClipRunes(f.Answer, maxFeedbackAnswerCopyRunes)
}
