package types

import "time"

// Memory layer 3, the long-term profile, ported from Agent Memory's persona.
// A person's memory space gets a profile: who they are and how to answer
// them. The team scope gets its operating doctrine: the principles, routines
// and boundaries the team keeps to. Both are short Markdown documents built
// from the space's themes and notes, injected at the top of every turn.

// MemoryPersonaPolicy configures long-term profiles for a workspace.
type MemoryPersonaPolicy struct {
	// Enabled builds a profile for each person's memory.
	Enabled bool `json:"enabled"`
	// Team builds the team's operating doctrine from the team scope; it
	// needs the team scope to be on.
	Team bool `json:"team"`
	// MinNewNotes is how many notes a memory space gains before its profile
	// is reconsidered.
	MinNewNotes int `json:"min_new_notes"`
}

// Bounds for layer 3.
const (
	DefaultPersonaMinNewNotes = 10
	MaxPersonaMinNewNotes     = 200
	// MinNotesForPersona skips spaces too small to describe anyone.
	MinNotesForPersona = 4
	// MemoryPersonaMaxRunes bounds a person's profile, as Agent Memory does.
	MemoryPersonaMaxRunes = 2000
	// MemoryDoctrineMaxRunes bounds the team's operating doctrine.
	MemoryDoctrineMaxRunes = 1200
	// MemoryPersonaEditMaxRunes bounds a profile written by hand.
	MemoryPersonaEditMaxRunes = 4000
)

func (p *MemoryPersonaPolicy) normalize() {
	p.MinNewNotes = clampInt(p.MinNewNotes, DefaultPersonaMinNewNotes, 1, MaxPersonaMinNewNotes)
}

// PersonaPolicy returns the normalized profile policy; a nil config is off.
// The team doctrine also needs the team scope.
func (c *MemoryConfig) PersonaPolicy() MemoryPersonaPolicy {
	var p MemoryPersonaPolicy
	if c != nil && c.Persona != nil {
		p = *c.Persona
	}
	p.normalize()
	if !c.MemoryEnabled() {
		p.Enabled, p.Team = false, false
	}
	if p.Team && !c.SharedScopeEnabled(MemoryScopeWorkspace) {
		p.Team = false
	}
	return p
}

// MemoryPersona is the profile of one memory space.
type MemoryPersona struct {
	TenantID uint64 `json:"tenant_id"  gorm:"primaryKey"`
	// SubjectID is the memory space: a person, or the team scope subject.
	SubjectID string `json:"subject_id" gorm:"type:varchar(512);primaryKey"`
	Content   string `json:"content"    gorm:"type:text;not null;default:''"`
	// EditedAt is set when a person wrote the profile by hand. An edited
	// profile is never rewritten automatically, only by an explicit rebuild.
	EditedAt *time.Time `json:"edited_at"`
	BuiltAt  *time.Time `json:"built_at"`
	// NotesAtBuild is the space's note count when the profile was last
	// built or checked, so the next check waits for MinNewNotes more.
	NotesAtBuild int64 `json:"-"`
	// CheckedAt is when the change gate last looked at new notes.
	CheckedAt *time.Time `json:"checked_at"`
	LastError string     `json:"last_error" gorm:"type:text"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// TableName pins the table created by the layer 3 migration.
func (MemoryPersona) TableName() string { return "memory_personas" }

// MemoryPersonaPayload is the asynq task body for memory:persona.
type MemoryPersonaPayload struct {
	TenantID  uint64 `json:"tenant_id"`
	SubjectID string `json:"subject_id"`
	// Team writes the operating doctrine instead of a person's profile.
	Team bool `json:"team,omitempty"`
	// Force rebuilds now, skipping the change gate and an edited profile.
	Force    bool   `json:"force,omitempty"`
	Language string `json:"language,omitempty"`
}

// MemoryPersonaRequest replaces a profile's text by hand.
type MemoryPersonaRequest struct {
	Content string `json:"content"`
}
