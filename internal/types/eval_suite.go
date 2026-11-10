package types

import (
	"database/sql/driver"
	"encoding/json"
	"strings"
	"time"
)

// SessionKindEvaluation marks the hidden conversation a test question runs
// in. Conversation lists keep only kind ” so it never shows up there.
const SessionKindEvaluation = "evaluation"

// Bounds of a test set.
const (
	MaxEvalSetNameRunes        = 120
	MaxEvalCases               = 100
	MaxEvalQuestionRunes       = 2000
	MaxEvalExpectedAnswerRunes = 4000
	MaxEvalExpectedSources     = 10
)

// Status of a test run.
const (
	EvalRunRunning   = "running"
	EvalRunSucceeded = "succeeded"
	EvalRunFailed    = "failed"
)

// EvalSet is a workspace's list of reference questions for one agent.
type EvalSet struct {
	ID        string    `json:"id"         gorm:"type:varchar(36);primaryKey"`
	TenantID  uint64    `json:"tenant_id"  gorm:"not null;index"`
	Name      string    `json:"name"       gorm:"type:varchar(120);not null"`
	AgentID   string    `json:"agent_id"   gorm:"type:varchar(36);not null;default:''"`
	CreatedBy string    `json:"created_by" gorm:"type:varchar(36);not null;default:''"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Cases     []*EvalCase `json:"cases,omitempty" gorm:"-"`
	CaseCount int         `json:"case_count"      gorm:"-"`
	LastRun   *EvalRun    `json:"last_run,omitempty" gorm:"-"`
}

// TableName pins the table name.
func (EvalSet) TableName() string { return "eval_sets" }

// EvalCase is one reference question. ExpectedAnswer and ExpectedSources are
// both optional; a check without its expectation is skipped.
type EvalCase struct {
	ID              string      `json:"id"               gorm:"type:varchar(36);primaryKey"`
	SetID           string      `json:"set_id"           gorm:"type:varchar(36);not null;index"`
	TenantID        uint64      `json:"tenant_id"        gorm:"not null"`
	Position        int         `json:"position"         gorm:"not null;default:0"`
	Question        string      `json:"question"         gorm:"type:text;not null"`
	ExpectedAnswer  string      `json:"expected_answer"  gorm:"type:text;not null;default:''"`
	ExpectedSources StringArray `json:"expected_sources" gorm:"type:jsonb;not null;default:'[]'"`
	CreatedAt       time.Time   `json:"created_at"`
}

// TableName pins the table name.
func (EvalCase) TableName() string { return "eval_cases" }

// Normalize trims the fields and drops blank or repeated sources.
func (c *EvalCase) Normalize() {
	c.Question = strings.TrimSpace(c.Question)
	c.ExpectedAnswer = strings.TrimSpace(c.ExpectedAnswer)
	seen := map[string]bool{}
	sources := StringArray{}
	for _, s := range c.ExpectedSources {
		s = strings.TrimSpace(s)
		if s == "" || seen[strings.ToLower(s)] {
			continue
		}
		seen[strings.ToLower(s)] = true
		sources = append(sources, s)
	}
	c.ExpectedSources = sources
}

// EvalSummary aggregates the results of a run.
type EvalSummary struct {
	Answered        int     `json:"answered"`
	Failed          int     `json:"failed"`
	SourceChecked   int     `json:"source_checked"`
	SourceHits      int     `json:"source_hits"`
	CoverageChecked int     `json:"coverage_checked"`
	AvgCoverage     float64 `json:"avg_coverage"`
	JudgeChecked    int     `json:"judge_checked"`
	AvgJudge        float64 `json:"avg_judge"`
	AvgDurationMs   int64   `json:"avg_duration_ms"`
	TotalTokens     int     `json:"total_tokens"`
}

// Value implements driver.Valuer for JSON storage.
func (s EvalSummary) Value() (driver.Value, error) { return json.Marshal(s) }

// Scan implements sql.Scanner for JSON storage.
func (s *EvalSummary) Scan(value interface{}) error {
	var b []byte
	switch v := value.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return nil
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, s)
}

// EvalRun is one pass of a set through the agent.
type EvalRun struct {
	ID         string      `json:"id"          gorm:"type:varchar(36);primaryKey"`
	SetID      string      `json:"set_id"      gorm:"type:varchar(36);not null;index"`
	TenantID   uint64      `json:"tenant_id"   gorm:"not null;index"`
	AgentID    string      `json:"agent_id"    gorm:"type:varchar(36);not null;default:''"`
	AgentName  string      `json:"agent_name"  gorm:"type:varchar(255);not null;default:''"`
	Status     string      `json:"status"      gorm:"type:varchar(16);not null"`
	UseJudge   bool        `json:"use_judge"   gorm:"not null;default:false"`
	Total      int         `json:"total"       gorm:"not null;default:0"`
	Finished   int         `json:"finished"    gorm:"not null;default:0"`
	Summary    EvalSummary `json:"summary"     gorm:"type:jsonb;not null;default:'{}'"`
	Error      string      `json:"error"       gorm:"type:text;not null;default:''"`
	StartedBy  string      `json:"started_by"  gorm:"type:varchar(36);not null;default:''"`
	CreatedAt  time.Time   `json:"created_at"`
	FinishedAt *time.Time  `json:"finished_at"`

	Results []*EvalResult `json:"results,omitempty" gorm:"-"`
}

// TableName pins the table name.
func (EvalRun) TableName() string { return "eval_runs" }

// EvalResult is the outcome of one question in a run. A nil check means the
// case had no expectation for it, or the judge was off.
type EvalResult struct {
	ID          string      `json:"id"           gorm:"type:varchar(36);primaryKey"`
	RunID       string      `json:"run_id"       gorm:"type:varchar(36);not null;index"`
	CaseID      string      `json:"case_id"      gorm:"type:varchar(36);not null;default:''"`
	TenantID    uint64      `json:"tenant_id"    gorm:"not null"`
	Position    int         `json:"position"     gorm:"not null;default:0"`
	Question    string      `json:"question"     gorm:"type:text;not null"`
	Answer      string      `json:"answer"       gorm:"type:text;not null;default:''"`
	Sources     StringArray `json:"sources"      gorm:"type:jsonb;not null;default:'[]'"`
	SourceHit   *bool       `json:"source_hit"`
	Coverage    *float64    `json:"coverage"`
	JudgeScore  *int        `json:"judge_score"`
	JudgeReason string      `json:"judge_reason" gorm:"type:text;not null;default:''"`
	DurationMs  int64       `json:"duration_ms"  gorm:"not null;default:0"`
	Tokens      int         `json:"tokens"       gorm:"not null;default:0"`
	Error       string      `json:"error"        gorm:"type:text;not null;default:''"`
	CreatedAt   time.Time   `json:"created_at"`
}

// TableName pins the table name.
func (EvalResult) TableName() string { return "eval_results" }

// Summarize aggregates results into a run summary.
func Summarize(results []*EvalResult) EvalSummary {
	var s EvalSummary
	var coverageSum, judgeSum float64
	var durationSum int64
	for _, r := range results {
		if r.Error != "" {
			s.Failed++
			continue
		}
		s.Answered++
		durationSum += r.DurationMs
		s.TotalTokens += r.Tokens
		if r.SourceHit != nil {
			s.SourceChecked++
			if *r.SourceHit {
				s.SourceHits++
			}
		}
		if r.Coverage != nil {
			s.CoverageChecked++
			coverageSum += *r.Coverage
		}
		if r.JudgeScore != nil {
			s.JudgeChecked++
			judgeSum += float64(*r.JudgeScore)
		}
	}
	if s.Answered > 0 {
		s.AvgDurationMs = durationSum / int64(s.Answered)
	}
	if s.CoverageChecked > 0 {
		s.AvgCoverage = coverageSum / float64(s.CoverageChecked)
	}
	if s.JudgeChecked > 0 {
		s.AvgJudge = judgeSum / float64(s.JudgeChecked)
	}
	return s
}
