package types

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Project briefs and automatic themes (memory layer 2). A project is created
// by hand and fed by the conversations linked to it; a theme is grouped
// automatically from stored memories. Each workspace turns either on or both.

// MemoryProjectsPolicy configures hand-made projects for a workspace.
type MemoryProjectsPolicy struct {
	Enabled bool `json:"enabled"`
	// AutoUpdate refreshes a project's brief after its conversations; off means
	// briefs only change when someone edits or regenerates them.
	AutoUpdate bool `json:"auto_update"`
	// BriefRuneBudget bounds the brief injected into a turn.
	BriefRuneBudget int `json:"brief_rune_budget"`
}

// MemoryThemesPolicy configures automatic themes for a workspace.
type MemoryThemesPolicy struct {
	Enabled bool `json:"enabled"`
	// MaxThemes caps the themes kept per memory space.
	MaxThemes int `json:"max_themes"`
	// RebuildHours is the minimum time between two automatic regroupings.
	RebuildHours int `json:"rebuild_hours"`
	// RecallMaxThemes bounds how many theme summaries one turn injects.
	RecallMaxThemes int `json:"recall_max_themes"`
}

// Bounds for layer 2.
const (
	DefaultProjectBriefRuneBudget = 1500
	MaxProjectBriefRuneBudget     = 6000
	DefaultMaxMemoryThemes        = 8
	MaxMemoryThemes               = 30
	DefaultThemeRebuildHours      = 24
	MaxThemeRebuildHours          = 24 * 30
	DefaultRecallMaxThemes        = 2
	MaxRecallMaxThemes            = 6
	// MemoryThemeSummaryMaxRunes bounds one theme summary.
	MemoryThemeSummaryMaxRunes = 600
	// MemoryProjectBriefMaxRunes bounds a stored brief, whatever the recall budget.
	MemoryProjectBriefMaxRunes = 8000
)

func (p *MemoryProjectsPolicy) normalize() {
	p.BriefRuneBudget = clampInt(p.BriefRuneBudget, DefaultProjectBriefRuneBudget, 200, MaxProjectBriefRuneBudget)
}

func (p *MemoryThemesPolicy) normalize() {
	p.MaxThemes = clampInt(p.MaxThemes, DefaultMaxMemoryThemes, 1, MaxMemoryThemes)
	p.RebuildHours = clampInt(p.RebuildHours, DefaultThemeRebuildHours, 1, MaxThemeRebuildHours)
	p.RecallMaxThemes = clampInt(p.RecallMaxThemes, DefaultRecallMaxThemes, 1, MaxRecallMaxThemes)
}

// ProjectsPolicy returns the normalized projects policy; a nil config is off.
func (c *MemoryConfig) ProjectsPolicy() MemoryProjectsPolicy {
	var p MemoryProjectsPolicy
	if c != nil && c.Projects != nil {
		p = *c.Projects
	}
	p.normalize()
	if !c.MemoryEnabled() {
		p.Enabled = false
	}
	return p
}

// ThemesPolicy returns the normalized themes policy; a nil config is off.
func (c *MemoryConfig) ThemesPolicy() MemoryThemesPolicy {
	var p MemoryThemesPolicy
	if c != nil && c.Themes != nil {
		p = *c.Themes
	}
	p.normalize()
	if !c.MemoryEnabled() {
		p.Enabled = false
	}
	return p
}

// MemoryProject is a hand-made project whose brief the assistant keeps up to date.
type MemoryProject struct {
	ID          string `json:"id"          gorm:"type:varchar(36);primaryKey"`
	TenantID    uint64 `json:"tenant_id"   gorm:"not null;index"`
	Name        string `json:"name"        gorm:"type:varchar(200);not null"`
	Description string `json:"description" gorm:"type:text"`
	// AgentID binds every conversation with this agent to the project.
	AgentID string `json:"agent_id" gorm:"type:varchar(64);index"`
	// Brief is the Markdown summary injected into turns of the project.
	Brief          string     `json:"brief"            gorm:"type:text"`
	BriefUpdatedAt *time.Time `json:"brief_updated_at"`
	// BriefEditedAt is set when a person edited the brief by hand.
	BriefEditedAt *time.Time `json:"brief_edited_at"`
	// SourceCursor is the creation time of the newest message already folded into the brief.
	SourceCursor *time.Time `json:"-"`
	// PendingSince marks a brief waiting for an update.
	PendingSince *time.Time `json:"pending_since"`
	LastError    string     `json:"last_error"   gorm:"type:text"`
	CreatedBy    string     `json:"created_by"   gorm:"type:varchar(64)"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	// SessionCount is filled for listings; not stored.
	SessionCount int64 `json:"session_count" gorm:"-"`
}

// TableName pins the table created by the layer 2 migration.
func (MemoryProject) TableName() string { return "memory_projects" }

// BeforeCreate sets the primary key.
func (p *MemoryProject) BeforeCreate(_ *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

// MemoryProjectSession links a conversation to a project. A conversation
// belongs to at most one project.
type MemoryProjectSession struct {
	TenantID  uint64    `json:"tenant_id"  gorm:"not null;uniqueIndex:idx_mps_tenant_session,priority:1"`
	ProjectID string    `json:"project_id" gorm:"type:varchar(36);primaryKey"`
	SessionID string    `json:"session_id" gorm:"type:varchar(64);primaryKey;uniqueIndex:idx_mps_tenant_session,priority:2"` //nolint:lll
	CreatedAt time.Time `json:"created_at"`
}

// TableName pins the table created by the layer 2 migration.
func (MemoryProjectSession) TableName() string { return "memory_project_sessions" }

// MemoryTheme is an automatic grouping of one memory space's notes.
type MemoryTheme struct {
	ID       string `json:"id"        gorm:"type:varchar(36);primaryKey"`
	TenantID uint64 `json:"tenant_id" gorm:"not null;index:idx_memory_themes_subject,priority:1"`
	// SubjectID is the memory space: a person, or a shared scope subject.
	SubjectID string    `json:"subject_id" gorm:"type:varchar(512);not null;index:idx_memory_themes_subject,priority:2"`
	Title     string    `json:"title"      gorm:"type:varchar(200);not null"`
	Summary   string    `json:"summary"    gorm:"type:text"`
	ItemCount int       `json:"item_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName pins the table created by the layer 2 migration.
func (MemoryTheme) TableName() string { return "memory_themes" }

// BeforeCreate sets the primary key.
func (t *MemoryTheme) BeforeCreate(_ *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

// MemoryThemesState records when a memory space was last regrouped, so the
// periodic rebuild can be rate-limited per space.
type MemoryThemesState struct {
	TenantID  uint64    `gorm:"primaryKey"`
	SubjectID string    `gorm:"type:varchar(512);primaryKey"`
	BuiltAt   time.Time `gorm:"not null"`
}

// TableName pins the table created by the layer 2 migration.
func (MemoryThemesState) TableName() string { return "memory_themes_state" }

// MemoryProjectRequest creates or edits a project. A nil Brief leaves the brief untouched.
type MemoryProjectRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	AgentID     string  `json:"agent_id"`
	Brief       *string `json:"brief"`
}

// MemoryProjectBriefPayload is the asynq task body for memory:project_brief.
type MemoryProjectBriefPayload struct {
	TenantID  uint64 `json:"tenant_id"`
	ProjectID string `json:"project_id"`
	// Full rebuilds the brief from all linked conversations instead of folding new messages in.
	Full     bool   `json:"full,omitempty"`
	Language string `json:"language,omitempty"`
}

// MemoryThemesPayload is the asynq task body for memory:themes.
type MemoryThemesPayload struct {
	TenantID  uint64 `json:"tenant_id"`
	SubjectID string `json:"subject_id"`
	// Force skips the minimum interval between two rebuilds.
	Force    bool   `json:"force,omitempty"`
	Language string `json:"language,omitempty"`
}
