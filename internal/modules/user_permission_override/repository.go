package user_permission_override

import (
	"github.com/hoerilahyar/lms-api/internal/modules/permission"
	"github.com/hoerilahyar/lms-api/internal/modules/user"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) UserExists(userID uint64) (bool, error) {
	var count int64
	err := r.db.Model(&user.User{}).Where("id = ?", userID).Count(&count).Error
	return count > 0, err
}

func (r *Repository) CountPermissions(ids []uint64) (int64, error) {
	var count int64
	err := r.db.Model(&permission.Permission{}).Where("id IN ?", ids).Count(&count).Error
	return count, err
}

func (r *Repository) List(userID uint64) ([]UserPermissionOverride, error) {
	var rows []UserPermissionOverride
	err := r.db.Preload("Permission").Where("user_id = ?", userID).Order("id").Find(&rows).Error
	return rows, err
}

// Replace removes overrides that are not sent, then upserts the rest.
func (r *Repository) Replace(userID uint64, ids []uint64, rows []UserPermissionOverride) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		query := tx.Where("user_id = ?", userID)
		if len(ids) > 0 {
			query = query.Where("permission_id NOT IN ?", ids)
		}
		if err := query.Delete(&UserPermissionOverride{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}

		return tx.Omit("Permission").Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "permission_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"effect", "updated_at"}),
		}).Create(&rows).Error
	})
}

// Remove returns false if the override is not found.
func (r *Repository) Remove(userID, permissionID uint64) (bool, error) {
	result := r.db.
		Where("user_id = ? AND permission_id = ?", userID, permissionID).
		Delete(&UserPermissionOverride{})
	return result.RowsAffected > 0, result.Error
}
