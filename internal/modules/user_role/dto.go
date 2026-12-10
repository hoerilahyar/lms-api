package user_role

type ReplaceRequest struct {
	RoleIDs []uint64 `json:"role_ids" `
}
type RoleDTO struct {
	ID          uint64 `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}
type Response struct {
	UserID uint64    `json:"user_id"`
	Roles  []RoleDTO `json:"roles"`
}
