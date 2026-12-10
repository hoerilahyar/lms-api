package role

import (
	"time"

	"github.com/hoerilahyar/lms-api/internal/modules/permission"
)

type Role struct {
	ID          uint64                  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string                  `gorm:"type:varchar(100);not null" json:"name"`
	Code        string                  `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Description string                  `gorm:"type:text" json:"description"`
	IsSystem    bool                    `gorm:"default:false" json:"is_system"`
	Permissions []permission.Permission `gorm:"many2many:role_permissions;" json:"permissions"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
}

func (Role) TableName() string {
	return "roles"
}
