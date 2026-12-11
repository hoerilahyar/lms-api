package user_permission

import (
	"github.com/hoerilahyar/lms-api/internal/modules/user"
	"github.com/hoerilahyar/lms-api/internal/rbac"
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

func (r *Repository) List(userID uint64) ([]EffectivePermission, error) {
	return rbac.List(r.db, userID)
}
