package user_permission_override

import (
	"time"

	"github.com/hoerilahyar/lms-api/internal/modules/permission"
)

type UserPermissionOverride struct {
	ID           uint64                `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64                `gorm:"not null;uniqueIndex:uq_user_permission" json:"user_id"`
	PermissionID uint64                `gorm:"not null;uniqueIndex:uq_user_permission" json:"permission_id"`
	Effect       string                `gorm:"type:varchar(10);not null" json:"effect"`
	Permission   permission.Permission `gorm:"foreignKey:PermissionID;references:ID" json:"permission"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

func (UserPermissionOverride) TableName() string { return "user_permission_overrides" }
