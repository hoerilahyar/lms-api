package role_permission

import (
	"github.com/hoerilahyar/lms-api/internal/modules/permission"
	"github.com/hoerilahyar/lms-api/internal/modules/role"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) RoleExists(id uint64) (bool, error) {
	var count int64
	err := r.db.Model(&role.Role{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *Repository) PermissionExists(id uint64) (bool, error) {
	var count int64
	err := r.db.Model(&permission.Permission{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Assign returns false if the pair already exists.
func (r *Repository) Assign(roleID, permissionID uint64) (bool, error) {
	result := r.db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&RolePermission{RoleID: roleID, PermissionID: permissionID})
	return result.RowsAffected > 0, result.Error
}

// Revoke returns false if the pair is not found.
func (r *Repository) Revoke(roleID, permissionID uint64) (bool, error) {
	result := r.db.
		Where("role_id = ? AND permission_id = ?", roleID, permissionID).
		Delete(&RolePermission{})
	return result.RowsAffected > 0, result.Error
}
