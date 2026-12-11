package permission

import "time"

type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Code        string `json:"code" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"max=255"`
}

type UpdatePermissionRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"max=255"`
}

type PermissionResponse struct {
	ID          uint64    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ToPermissionResponse(item Permission) PermissionResponse {
	return PermissionResponse{
		ID:          item.ID,
		Name:        item.Name,
		Code:        item.Code,
		Description: item.Description,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
