package user_role

import (
	"errors"

	"github.com/hoerilahyar/lms-api/internal/modules/role"
	"github.com/hoerilahyar/lms-api/internal/modules/user"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrRoleNotFound = errors.New("one or more roles not found")
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db} }
func (r *Repository) List(uid uint64) ([]role.Role, error) {
	var u user.User
	if e := r.db.Select("id").First(&u, uid).Error; e != nil {
		return nil, e
	}
	var rows []role.Role
	e := r.db.Table("roles").Joins("JOIN user_roles ur ON ur.role_id=roles.id").Where("ur.user_id=?", uid).Order("roles.id").Find(&rows).Error
	return rows, e
}
func (r *Repository) Replace(uid uint64, ids []uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var u user.User
		if e := tx.Select("id").First(&u, uid).Error; e != nil {
			return e
		}
		seen := map[uint64]bool{}
		for _, id := range ids {
			if id == 0 || seen[id] {
				return errors.New("invalid or duplicate role ID")
			}
			seen[id] = true
		}
		if len(ids) > 0 {
			var n int64
			if e := tx.Model(&role.Role{}).Where("id IN ?", ids).Count(&n).Error; e != nil {
				return e
			}
			if n != int64(len(ids)) {
				return ErrRoleNotFound
			}
		}
		if e := tx.Where("user_id=?", uid).Delete(&UserRole{}).Error; e != nil {
			return e
		}
		rows := make([]UserRole, 0, len(ids))
		for _, id := range ids {
			rows = append(rows, UserRole{UserID: uid, RoleID: id})
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.Create(&rows).Error
	})
}
func (r *Repository) Remove(uid, rid uint64) error {
	res := r.db.Where("user_id=? AND role_id=?", uid, rid).Delete(&UserRole{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
