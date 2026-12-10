package user_permission

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/pkg/response"
	"gorm.io/gorm"
)

type Handler struct{ s *Service }

func NewHandler(s *Service) *Handler { return &Handler{s} }
func (h *Handler) Get(c *gin.Context) {
	id, e := strconv.ParseUint(c.Param("id"), 10, 64)
	if e != nil || id == 0 {
		response.Error(c, 400, "Invalid user ID")
		return
	}
	v, e := h.s.Get(id)
	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			response.Error(c, 404, "User not found")
		} else {
			response.Error(c, 500, "Internal server error")
		}
		return
	}
	response.Success(c, 200, "Effective permissions retrieved successfully", v)
}
