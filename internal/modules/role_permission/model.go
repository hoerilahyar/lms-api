package role_permission

import "time"

type RolePermission struct {
	RoleID       uint64    `gorm:"primaryKey;column:role_id" json:"role_id"`
	PermissionID uint64    `gorm:"primaryKey;column:permission_id" json:"permission_id"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}
