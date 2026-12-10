package user_permission_override

import (
	"errors"

	"github.com/hoerilahyar/lms-api/internal/modules/permission"
	"github.com/hoerilahyar/lms-api/internal/modules/user"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrPermissionNotFound = errors.New("one or more permissions not found")

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(uid uint64) ([]UserPermissionOverride, error) {
	var u user.User

	if err := r.db.Select("id").First(&u, uid).Error; err != nil {
		return nil, err
	}

	var rows []UserPermissionOverride

	err := r.db.
		Preload("Permission").
		Where("user_id = ?", uid).
		Order("id").
		Find(&rows).Error

	return rows, err
}

func (r *Repository) Replace(uid uint64, inputs []Input) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 1. Validate user.
		var u user.User

		if err := tx.Select("id").First(&u, uid).Error; err != nil {
			return err
		}

		// 2. Validate input.
		seen := make(map[uint64]bool)
		ids := make([]uint64, 0, len(inputs))

		for _, v := range inputs {
			if v.PermissionID == 0 || seen[v.PermissionID] {
				return errors.New("invalid or duplicate permission ID")
			}

			if v.Effect != "allow" && v.Effect != "deny" {
				return errors.New("effect must be allow or deny")
			}

			seen[v.PermissionID] = true
			ids = append(ids, v.PermissionID)
		}

		// 3. Validate permission IDs.
		if len(ids) > 0 {
			var count int64

			if err := tx.
				Model(&permission.Permission{}).
				Where("id IN ?", ids).
				Count(&count).Error; err != nil {
				return err
			}

			if count != int64(len(ids)) {
				return ErrPermissionNotFound
			}
		}

		// 4. Delete overrides not included in the new request.
		query := tx.Where("user_id = ?", uid)

		if len(ids) > 0 {
			query = query.Where("permission_id NOT IN ?", ids)
		}

		if err := query.Delete(&UserPermissionOverride{}).Error; err != nil {
			return err
		}

		// 5. Upsert existing overrides or insert new ones.
		if len(inputs) == 0 {
			return nil
		}

		rows := make([]UserPermissionOverride, 0, len(inputs))

		for _, v := range inputs {
			rows = append(rows, UserPermissionOverride{
				UserID:       uid,
				PermissionID: v.PermissionID,
				Effect:       v.Effect,
			})
		}

		return tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "user_id"},
				{Name: "permission_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"effect",
				"updated_at",
			}),
		}).Create(&rows).Error
	})
}

func (r *Repository) Delete(uid, pid uint64) error {
	res := r.db.
		Where("user_id = ? AND permission_id = ?", uid, pid).
		Delete(&UserPermissionOverride{})

	if res.Error != nil {
		return res.Error
	}

	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
