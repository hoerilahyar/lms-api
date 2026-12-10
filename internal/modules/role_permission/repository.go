package role_permission

import (
	"errors"

	"github.com/hoerilahyar/lms-api/internal/modules/permission"
	"github.com/hoerilahyar/lms-api/internal/modules/role"
	"gorm.io/gorm"
)

var (
	ErrRoleNotFound       = errors.New("role not found")
	ErrPermissionNotFound = errors.New("permission not found")
	ErrAlreadyAssigned    = errors.New("permission already assigned to role")
	ErrAssignmentNotFound = errors.New("role permission assignment not found")
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Assign permission to role.
func (r *Repository) AssignPermission(roleID uint64, permissionID uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var roleItem role.Role

		if err := tx.Select("id").
			First(&roleItem, roleID).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrRoleNotFound
			}

			return err
		}

		var permissionItem permission.Permission

		if err := tx.Select("id").
			First(&permissionItem, permissionID).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPermissionNotFound
			}

			return err
		}

		var count int64

		if err := tx.Table("role_permissions").
			Where("role_id = ? AND permission_id = ?", roleID, permissionID).
			Count(&count).Error; err != nil {
			return err
		}

		if count > 0 {
			return ErrAlreadyAssigned
		}

		return tx.Exec(`
			INSERT INTO role_permissions (role_id, permission_id)
			VALUES (?, ?)
		`, roleID, permissionID).Error
	})
}

// Revoke permission from role.
func (r *Repository) RevokePermission(roleID uint64, permissionID uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(`
			DELETE FROM role_permissions
			WHERE role_id = ? AND permission_id = ?
		`, roleID, permissionID)

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return ErrAssignmentNotFound
		}

		return nil
	})
}
