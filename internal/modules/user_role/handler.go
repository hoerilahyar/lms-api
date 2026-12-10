package user_role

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
	uid, ok := parse(c, "id")
	if !ok {
		return
	}
	v, e := h.s.Get(uid)
	if e != nil {
		h.fail(c, e)
		return
	}
	response.Success(c, 200, "User roles retrieved successfully", v)
}
func (h *Handler) Replace(c *gin.Context) {
	uid, ok := parse(c, "id")
	if !ok {
		return
	}
	var q ReplaceRequest
	if e := c.ShouldBindJSON(&q); e != nil {
		response.ValidationError(c, 400, "Invalid request", e.Error())
		return
	}
	if e := h.s.Replace(uid, q); e != nil {
		h.fail(c, e)
		return
	}
	v, e := h.s.Get(uid)
	if e != nil {
		h.fail(c, e)
		return
	}
	response.Success(c, 200, "User roles updated successfully", v)
}
func (h *Handler) Remove(c *gin.Context) {
	uid, ok := parse(c, "id")
	if !ok {
		return
	}
	rid, ok := parse(c, "role_id")
	if !ok {
		return
	}
	if e := h.s.Remove(uid, rid); e != nil {
		h.fail(c, e)
		return
	}
	response.Success(c, 200, "User role removed successfully", nil)
}
func parse(c *gin.Context, k string) (uint64, bool) {
	v, e := strconv.ParseUint(c.Param(k), 10, 64)
	if e != nil || v == 0 {
		response.Error(c, 400, "Invalid ID")
		return 0, false
	}
	return v, true
}
func (h *Handler) fail(c *gin.Context, e error) {
	switch {
	case errors.Is(e, gorm.ErrRecordNotFound), errors.Is(e, ErrUserNotFound):
		response.Error(c, 404, e.Error())
	case errors.Is(e, ErrRoleNotFound):
		response.Error(c, 400, e.Error())
	default:
		response.Error(c, 500, "Internal server error")
	}
}
