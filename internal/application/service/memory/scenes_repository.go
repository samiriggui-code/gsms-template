package memory

import (
	"context"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// sceneRepository stores layer 2: projects, their linked conversations, and themes.
// Every query is filtered by tenant.
type sceneRepository struct {
	db *gorm.DB
}

func (r *sceneRepository) listProjects(ctx context.Context, tenantID uint64) ([]*types.MemoryProject, error) {
	var out []*types.MemoryProject
	if err := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID).
		Order("updated_at DESC").Find(&out).Error; err != nil {
		return nil, err
	}
	for _, p := range out {
		if err := r.db.WithContext(ctx).Model(&types.MemoryProjectSession{}).
			Where("tenant_id = ? AND project_id = ?", tenantID, p.ID).Count(&p.SessionCount).Error; err != nil {
			return nil, err
		}
	}
	return out, nil
}

// getProject returns the project, or (nil, nil) when it does not exist in the tenant.
func (r *sceneRepository) getProject(ctx context.Context, tenantID uint64, id string) (*types.MemoryProject, error) {
	var rows []*types.MemoryProject
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).
		Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

func (r *sceneRepository) saveProject(ctx context.Context, p *types.MemoryProject) error {
	p.UpdatedAt = time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = p.UpdatedAt
	}
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *sceneRepository) deleteProject(ctx context.Context, tenantID uint64, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND project_id = ?", tenantID, id).
			Delete(&types.MemoryProjectSession{}).Error; err != nil {
			return err
		}
		return tx.Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&types.MemoryProject{}).Error
	})
}

// projectForSession returns the project a conversation is linked to, if any.
func (r *sceneRepository) projectForSession(
	ctx context.Context, tenantID uint64, sessionID string,
) (*types.MemoryProject, error) {
	var link []types.MemoryProjectSession
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND session_id = ?", tenantID, sessionID).
		Limit(1).Find(&link).Error; err != nil || len(link) == 0 {
		return nil, err
	}
	return r.getProject(ctx, tenantID, link[0].ProjectID)
}

// projectForAgent returns the project bound to an agent, if any.
func (r *sceneRepository) projectForAgent(
	ctx context.Context, tenantID uint64, agentID string,
) (*types.MemoryProject, error) {
	var rows []*types.MemoryProject
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND agent_id = ?", tenantID, agentID).
		Order("created_at").Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

// linkSession attaches a conversation to a project, moving it from any other project.
func (r *sceneRepository) linkSession(ctx context.Context, tenantID uint64, projectID, sessionID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND session_id = ?", tenantID, sessionID).
			Delete(&types.MemoryProjectSession{}).Error; err != nil {
			return err
		}
		return tx.Create(&types.MemoryProjectSession{
			TenantID: tenantID, ProjectID: projectID, SessionID: sessionID, CreatedAt: time.Now().UTC(),
		}).Error
	})
}

func (r *sceneRepository) unlinkSession(ctx context.Context, tenantID uint64, projectID, sessionID string) error {
	return r.db.WithContext(ctx).
		Where("tenant_id = ? AND project_id = ? AND session_id = ?", tenantID, projectID, sessionID).
		Delete(&types.MemoryProjectSession{}).Error
}

func (r *sceneRepository) projectSessions(ctx context.Context, tenantID uint64, projectID string) ([]string, error) {
	var ids []string
	err := r.db.WithContext(ctx).Model(&types.MemoryProjectSession{}).
		Where("tenant_id = ? AND project_id = ?", tenantID, projectID).
		Order("created_at").Pluck("session_id", &ids).Error
	return ids, err
}

func (r *sceneRepository) listThemes(
	ctx context.Context, tenantID uint64, subjectID string,
) ([]*types.MemoryTheme, error) {
	var out []*types.MemoryTheme
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND subject_id = ?", tenantID, subjectID).
		Order("item_count DESC, title").Find(&out).Error
	return out, err
}

// replaceThemes swaps a memory space's themes for a freshly computed set.
func (r *sceneRepository) replaceThemes(
	ctx context.Context, tenantID uint64, subjectID string, themes []*types.MemoryTheme,
) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND subject_id = ?", tenantID, subjectID).
			Delete(&types.MemoryTheme{}).Error; err != nil {
			return err
		}
		for _, t := range themes {
			t.TenantID, t.SubjectID, t.CreatedAt, t.UpdatedAt = tenantID, subjectID, now, now
			if err := tx.Create(t).Error; err != nil {
				return err
			}
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "subject_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"built_at"}),
		}).Create(&types.MemoryThemesState{TenantID: tenantID, SubjectID: subjectID, BuiltAt: now}).Error
	})
}

// themesBuiltAt is when a memory space was last regrouped; zero when never.
func (r *sceneRepository) themesBuiltAt(ctx context.Context, tenantID uint64, subjectID string) (time.Time, error) {
	var rows []types.MemoryThemesState
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND subject_id = ?", tenantID, subjectID).
		Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
		return time.Time{}, err
	}
	return rows[0].BuiltAt, nil
}

// getPersona returns a memory space's profile, nil when it has none.
func (r *sceneRepository) getPersona(
	ctx context.Context, tenantID uint64, subjectID string,
) (*types.MemoryPersona, error) {
	var rows []types.MemoryPersona
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND subject_id = ?", tenantID, subjectID).
		Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

// savePersona writes a memory space's profile, creating the row if needed.
func (r *sceneRepository) savePersona(ctx context.Context, p *types.MemoryPersona) error {
	p.UpdatedAt = time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = p.UpdatedAt
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "subject_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"content", "edited_at", "built_at", "notes_at_build", "checked_at", "last_error", "updated_at",
		}),
	}).Create(p).Error
}

// deletePersona removes a memory space's profile.
func (r *sceneRepository) deletePersona(ctx context.Context, tenantID uint64, subjectID string) error {
	return r.db.WithContext(ctx).Where("tenant_id = ? AND subject_id = ?", tenantID, subjectID).
		Delete(&types.MemoryPersona{}).Error
}
