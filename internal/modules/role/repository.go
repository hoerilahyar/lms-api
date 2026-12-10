package role

import (
	"github.com/hoerilahyar/lms-api/internal/modules/permission"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(item *Role) error {
	return r.db.Create(item).Error
}

func (r *Repository) FindAll() ([]Role, error) {
	var roles []Role

	err := r.db.
		Preload("Permissions").
		Order("created_at DESC").
		Find(&roles).Error

	return roles, err
}

func (r *Repository) FindByID(id uint64) (*Role, error) {
	var item Role

	err := r.db.
		Preload("Permissions").
		First(&item, id).Error

	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *Repository) FindByCode(code string) (*Role, error) {
	var item Role

	err := r.db.Where("code = ?", code).First(&item).Error
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *Repository) FindPermissionsByIDs(
	ids []uint64,
) ([]permission.Permission, error) {
	var permissions []permission.Permission

	if len(ids) == 0 {
		return permissions, nil
	}

	err := r.db.Where("id IN ?", ids).Find(&permissions).Error
	return permissions, err
}

func (r *Repository) Update(item *Role) error {
	return r.db.Save(item).Error
}

func (r *Repository) ReplacePermissions(
	item *Role,
	permissions []permission.Permission,
) error {
	return r.db.Model(item).
		Association("Permissions").
		Replace(permissions)
}

func (r *Repository) Delete(id uint64) error {
	result := r.db.Delete(&Role{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *Repository) ExistsByCode(code string) (bool, error) {
	var count int64

	err := r.db.Model(&Role{}).
		Where("code = ?", code).
		Count(&count).Error

	return count > 0, err
}
