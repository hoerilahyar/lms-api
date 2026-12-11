package auth

import (
	"time"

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

func (r *Repository) FindUserByEmail(email string) (*user.User, error) {
	var u user.User

	err := r.db.Where("LOWER(email) = LOWER(?)", email).
		First(&u).Error

	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *Repository) FindUserByID(id uint64) (*user.User, error) {
	var u user.User

	err := r.db.First(&u, id).Error
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *Repository) GetRoles(userID uint64) ([]string, error) {
	var roles []string

	err := r.db.Table("roles").
		Select("roles.code").
		Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ?", userID).
		Order("roles.code").
		Pluck("roles.code", &roles).Error

	return roles, err
}

func (r *Repository) GetPermissions(userID uint64) ([]string, error) {
	rows, err := rbac.List(r.db, userID)
	if err != nil {
		return nil, err
	}

	codes := make([]string, 0, len(rows))
	for _, row := range rows {
		codes = append(codes, row.Code)
	}

	return codes, nil
}

func (r *Repository) UpdateLastLogin(userID uint64) error {
	return r.db.Model(&user.User{}).
		Where("id = ?", userID).
		UpdateColumn("last_login_at", time.Now()).Error
}

func (r *Repository) CreateRefreshToken(token *RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *Repository) FindRefreshToken(hash string) (*RefreshToken, error) {
	var token RefreshToken

	err := r.db.Where("token_hash = ?", hash).
		First(&token).Error

	if err != nil {
		return nil, err
	}

	return &token, nil
}

// RevokeRefreshToken returns false if the token has already been revoked,
// ensuring that two simultaneous refresh requests cannot use the same token.
func (r *Repository) RevokeRefreshToken(hash string) (bool, error) {
	result := r.db.Model(&RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", hash).
		Update("revoked_at", time.Now())
	return result.RowsAffected > 0, result.Error
}
