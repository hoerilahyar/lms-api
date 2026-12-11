package role_permission

type RolePermissionResponse struct {
	RoleID       uint64 `json:"role_id"`
	PermissionID uint64 `json:"permission_id"`
	Message      string `json:"message"`
}
