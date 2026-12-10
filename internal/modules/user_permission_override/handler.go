package user_permission_override

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/pkg/response"
	"gorm.io/gorm"
)

type Handler struct{ s *Service }

func NewHandler(s *Service) *Handler { return &Handler{s} }
func (h *Handler) List(c *gin.Context) {
	uid, ok := parse(c, "id")
	if !ok {
		return
	}
	v, e := h.s.List(uid)
	if e != nil {
		h.fail(c, e)
		return
	}
	response.Success(c, 200, "Permission overrides retrieved successfully", v)
}
func (h *Handler) Replace(c *gin.Context) {
	uid, ok := parse(c, "id")
	if !ok {
		return
	}
	var q SetRequest
	if e := c.ShouldBindJSON(&q); e != nil {
		response.ValidationError(c, 400, "Invalid request", e.Error())
		return
	}
	if e := h.s.Replace(uid, q); e != nil {
		h.fail(c, e)
		return
	}
	v, e := h.s.List(uid)
	if e != nil {
		h.fail(c, e)
		return
	}
	response.Success(c, 200, "Permission overrides updated successfully", v)
}
func (h *Handler) Delete(c *gin.Context) {
	uid, ok := parse(c, "id")
	if !ok {
		return
	}
	pid, ok := parse(c, "permission_id")
	if !ok {
		return
	}
	if e := h.s.Delete(uid, pid); e != nil {
		h.fail(c, e)
		return
	}
	response.Success(c, 200, "Permission override deleted successfully", nil)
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
	case errors.Is(e, gorm.ErrRecordNotFound), errors.Is(e, ErrNotFound):
		response.Error(c, 404, e.Error())
	case errors.Is(e, ErrPermissionNotFound):
		response.Error(c, 400, e.Error())
	default:
		response.Error(c, 500, "Internal server error")
	}
}
