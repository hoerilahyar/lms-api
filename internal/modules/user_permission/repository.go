package user_permission

import (
	"github.com/hoerilahyar/lms-api/internal/modules/user"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db}
}

func (r *Repository) GetEffective(uid uint64) ([]EffectivePermission, error) {
	var u user.User
	if e := r.db.Select("id").First(&u, uid).Error; e != nil {
		return nil, e
	}
	var rows []EffectivePermission
	e := r.db.Raw(`
	SELECT p.id,p.name,p.code
	FROM permissions p
	WHERE (
		EXISTS(SELECT 1 FROM user_roles ur JOIN role_permissions rp ON rp.role_id=ur.role_id WHERE ur.user_id=? AND rp.permission_id=p.id)
		OR EXISTS(SELECT 1 FROM user_permission_overrides upo WHERE upo.user_id=? AND upo.permission_id=p.id AND upo.effect='allow')
	)
	AND NOT EXISTS(SELECT 1 FROM user_permission_overrides upo WHERE upo.user_id=? AND upo.permission_id=p.id AND upo.effect='deny')
	ORDER BY p.code ASC
 `, uid, uid, uid).Scan(&rows).Error
	if rows == nil {
		rows = []EffectivePermission{}
	}
	return rows, e
}
