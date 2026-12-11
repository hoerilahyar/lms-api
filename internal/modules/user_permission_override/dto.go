package user_permission_override

type SetRequest struct {
	Permissions []Input `json:"permissions" binding:"required,unique=PermissionID,dive"`
}

type Input struct {
	PermissionID uint64 `json:"permission_id" binding:"required"`
	Effect       string `json:"effect" binding:"required,oneof=allow deny"`
}

type Response struct {
	ID         uint64        `json:"id"`
	UserID     uint64        `json:"user_id"`
	Permission PermissionDTO `json:"permission"`
	Effect     string        `json:"effect"`
}

type PermissionDTO struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}
