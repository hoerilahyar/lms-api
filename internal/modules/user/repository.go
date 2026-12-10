package user

import (
	"strings"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(u *User) error {
	return r.db.Create(u).Error
}

func (r *Repository) FindAll() ([]User, error) {
	var users []User

	err := r.db.
		Order("id DESC").
		Find(&users).Error

	return users, err
}

func (r *Repository) FindByID(id uint64) (*User, error) {
	var u User

	err := r.db.First(&u, id).Error
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *Repository) ExistsEmail(
	email string,
	excludeID uint64,
) (bool, error) {
	var count int64

	query := r.db.
		Model(&User{}).
		Where("LOWER(email) = ?", strings.ToLower(email))

	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}

	err := query.Count(&count).Error

	return count > 0, err
}

func (r *Repository) Update(u *User) error {
	updates := map[string]interface{}{
		"name":  u.Name,
		"email": u.Email,
	}

	if u.IsActive {
		updates["is_active"] = true
	} else {
		updates["is_active"] = false
	}

	return r.db.Model(u).Updates(updates).Error
}

func (r *Repository) Delete(u *User) error {
	return r.db.Delete(u).Error
}
