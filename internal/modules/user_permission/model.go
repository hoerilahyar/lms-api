package user_permission

// EffectivePermission is a query projection, not a persisted table.
type EffectivePermission struct {
	ID   uint64 `gorm:"column:id" json:"id"`
	Name string `gorm:"column:name" json:"name"`
	Code string `gorm:"column:code" json:"code"`
}
