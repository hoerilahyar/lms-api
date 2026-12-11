package role

import "time"

type CreateRoleRequest struct {
	Name          string   `json:"name" binding:"required,min=3,max=100"`
	Code          string   `json:"code" binding:"required,min=3,max=50"`
	Description   string   `json:"description" binding:"max=255"`
	PermissionIDs []uint64 `json:"permission_ids"`
}

type UpdateRoleRequest struct {
	Name          string    `json:"name" binding:"required,min=3,max=100"`
	Description   string    `json:"description" binding:"max=255"`
	PermissionIDs *[]uint64 `json:"permission_ids"`
}

type RoleResponse struct {
	ID          uint64              `json:"id"`
	Name        string              `json:"name"`
	Code        string              `json:"code"`
	Description string              `json:"description"`
	IsSystem    bool                `json:"is_system"`
	Permissions []RolePermissionDTO `json:"permissions"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

type RolePermissionDTO struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

func ToRoleResponse(item Role) RoleResponse {
	permissions := make([]RolePermissionDTO, 0, len(item.Permissions))

	for _, p := range item.Permissions {
		permissions = append(permissions, RolePermissionDTO{
			ID:   p.ID,
			Name: p.Name,
			Code: p.Code,
		})
	}

	return RoleResponse{
		ID:          item.ID,
		Name:        item.Name,
		Code:        item.Code,
		Description: item.Description,
		IsSystem:    item.IsSystem,
		Permissions: permissions,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
