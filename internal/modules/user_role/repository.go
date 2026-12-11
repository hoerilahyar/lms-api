package user_role

import (
	"github.com/hoerilahyar/lms-api/internal/modules/role"
	"github.com/hoerilahyar/lms-api/internal/modules/user"
	"gorm.io/gorm"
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

func (r *Repository) CountRoles(ids []uint64) (int64, error) {
	var count int64
	err := r.db.Model(&role.Role{}).Where("id IN ?", ids).Count(&count).Error
	return count, err
}

func (r *Repository) List(userID uint64) ([]role.Role, error) {
	var roles []role.Role
	err := r.db.
		Joins("JOIN user_roles ur ON ur.role_id = roles.id").
		Where("ur.user_id = ?", userID).
		Order("roles.id").
		Find(&roles).Error
	return roles, err
}

func (r *Repository) Replace(userID uint64, roleIDs []uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&UserRole{}).Error; err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}

		rows := make([]UserRole, 0, len(roleIDs))
		for _, roleID := range roleIDs {
			rows = append(rows, UserRole{UserID: userID, RoleID: roleID})
		}
		return tx.Create(&rows).Error
	})
}

// Remove returns false if the user does not have that role.
func (r *Repository) Remove(userID, roleID uint64) (bool, error) {
	result := r.db.Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&UserRole{})
	return result.RowsAffected > 0, result.Error
}
