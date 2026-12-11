package user_permission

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

// GET /users/:id/permissions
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

	response.OK(c, "Effective permissions retrieved successfully", result)
}
