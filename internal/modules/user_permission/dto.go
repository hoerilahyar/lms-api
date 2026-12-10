package user_permission

type Response struct {
	UserID      uint64                `json:"user_id"`
	Permissions []EffectivePermission `json:"permissions"`
}
