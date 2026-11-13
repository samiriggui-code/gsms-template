package repository

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Tencent/WeKnora/internal/types"
)

// errWebUserDeleted means the canonical web user row is already soft-deleted.
// Session create returns it as-is.
var errWebUserDeleted = errors.New("repository: web user is deleted")

// afterWebUserLock runs after lockLiveWebUser has locked a users row and
// before it returns. Tests insert a session on that same transaction; they
// clear the hook with t.Cleanup.
var afterWebUserLock func(tx *gorm.DB)

// forUpdate adds a row lock where the dialect has one. SQLite serializes
// writers already.
func forUpdate(tx *gorm.DB) *gorm.DB {
	switch tx.Name() {
	case "postgres", "mysql":
		return tx.Clauses(clause.Locking{Strength: "UPDATE"})
	default:
		return tx
	}
}

// lockLiveWebUser locks a canonical web user's row. Other owner ids are
// not web accounts and must not touch the users table. No row means this
// id is not a web account. A soft-deleted row returns errWebUserDeleted
// while the lock is still held.
func lockLiveWebUser(tx *gorm.DB, userID string) error {
	if !isCanonicalUUID(userID) {
		return nil
	}
	var row struct {
		ID        string
		DeletedAt gorm.DeletedAt
	}
	err := forUpdate(tx.Unscoped().Model(&types.User{})).
		Select("id", "deleted_at").
		Where("id = ?", userID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if afterWebUserLock != nil {
		afterWebUserLock(tx)
	}
	if row.DeletedAt.Valid {
		return errWebUserDeleted
	}
	return nil
}

// isCanonicalUUID reports whether s is a lowercase, hyphenated UUID, the
// only form web account ids take.
func isCanonicalUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				return false
			}
		}
	}
	return true
}
