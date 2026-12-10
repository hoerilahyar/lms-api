package permission

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(item *Permission) error {
	return r.db.Create(item).Error
}

func (r *Repository) FindAll() ([]Permission, error) {
	var items []Permission

	err := r.db.
		Order("created_at DESC").
		Find(&items).Error

	return items, err
}

func (r *Repository) FindByID(id uint64) (*Permission, error) {
	var item Permission

	err := r.db.First(&item, id).Error
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *Repository) Update(item *Permission) error {
	return r.db.Save(item).Error
}

func (r *Repository) Delete(id uint64) error {
	result := r.db.Delete(&Permission{}, id)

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

	err := r.db.Model(&Permission{}).
		Where("code = ?", code).
		Count(&count).Error

	return count > 0, err
}
