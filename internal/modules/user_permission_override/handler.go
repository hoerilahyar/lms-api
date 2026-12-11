package user_permission_override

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

// GET /users/:id/permission-overrides
func (h *Handler) List(c *gin.Context) {
	userID, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	result, err := h.service.List(userID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Permission overrides retrieved successfully", result)
}

// PUT /users/:id/permission-overrides
func (h *Handler) Replace(c *gin.Context) {
	userID, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	var req SetRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Replace(userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Permission overrides updated successfully", result)
}

// DELETE /users/:id/permission-overrides/:permission_id
func (h *Handler) Remove(c *gin.Context) {
	userID, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	permissionID, ok := httpx.ParamID(c, "permission_id")
	if !ok {
		return
	}

	if err := h.service.Remove(userID, permissionID); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Permission override deleted successfully", nil)
}
