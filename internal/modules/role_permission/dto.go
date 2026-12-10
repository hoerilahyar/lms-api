package role_permission

type AssignPermissionRequest struct {
	PermissionID uint64 `json:"permission_id" binding:"required,gt=0"`
}

type RolePermissionResponse struct {
	RoleID       uint64 `json:"role_id"`
	PermissionID uint64 `json:"permission_id"`
	Message      string `json:"message"`
}
