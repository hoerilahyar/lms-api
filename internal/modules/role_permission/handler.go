package role_permission

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/pkg/httpx"
	"github.com/hoerilahyar/lms-api/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// POST /roles/:id/permissions/:permission_id
func (h *Handler) Assign(c *gin.Context) {
	roleID, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	permissionID, ok := httpx.ParamID(c, "permission_id")
	if !ok {
		return
	}

	result, err := h.service.Assign(roleID, permissionID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "Permission assigned successfully", result)
}

// DELETE /roles/:id/permissions/:permission_id
func (h *Handler) Revoke(c *gin.Context) {
	roleID, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	permissionID, ok := httpx.ParamID(c, "permission_id")
	if !ok {
		return
	}

	result, err := h.service.Revoke(roleID, permissionID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Permission revoked successfully", result)
}
