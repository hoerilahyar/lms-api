package user_role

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

// GET /users/:id/roles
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

	response.OK(c, "User roles retrieved successfully", result)
}

// PUT /users/:id/roles
func (h *Handler) Replace(c *gin.Context) {
	userID, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	var req ReplaceRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Replace(userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "User roles updated successfully", result)
}

// DELETE /users/:id/roles/:role_id
func (h *Handler) Remove(c *gin.Context) {
	userID, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	roleID, ok := httpx.ParamID(c, "role_id")
	if !ok {
		return
	}

	if err := h.service.Remove(userID, roleID); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "User role removed successfully", nil)
}
