package role_permission

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/pkg/response"
	"gorm.io/gorm"
)

type Handler struct {
	service *Service
}

func NewHandler(db *gorm.DB) *Handler {
	repo := NewRepository(db)
	service := NewService(repo)

	return &Handler{
		service: service,
	}
}

// POST /roles/:id/permissions/:permission_id
func (h *Handler) AssignPermission(c *gin.Context) {
	roleID, permissionID, ok := parseIDs(c)
	if !ok {
		return
	}

	item, err := h.service.AssignPermission(roleID, permissionID)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusCreated,
		"Permission assigned successfully",
		item,
	)
}

// DELETE /roles/:id/permissions/:permission_id
func (h *Handler) RevokePermission(c *gin.Context) {
	roleID, permissionID, ok := parseIDs(c)
	if !ok {
		return
	}

	item, err := h.service.RevokePermission(roleID, permissionID)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Permission revoked successfully",
		item,
	)
}

func parseIDs(c *gin.Context) (uint64, uint64, bool) {
	roleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || roleID == 0 {
		response.Error(
			c,
			http.StatusBadRequest,
			"Invalid role ID",
		)
		return 0, 0, false
	}

	permissionID, err := strconv.ParseUint(
		c.Param("permission_id"),
		10,
		64,
	)
	if err != nil || permissionID == 0 {
		response.Error(
			c,
			http.StatusBadRequest,
			"Invalid permission ID",
		)
		return 0, 0, false
	}

	return roleID, permissionID, true
}

func handleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrRoleNotFound):
		response.Error(
			c,
			http.StatusNotFound,
			"Role not found",
		)

	case errors.Is(err, ErrPermissionNotFound):
		response.Error(
			c,
			http.StatusNotFound,
			"Permission not found",
		)

	case errors.Is(err, ErrAlreadyAssigned):
		response.Error(
			c,
			http.StatusConflict,
			"Permission already assigned to role",
		)

	case errors.Is(err, ErrAssignmentNotFound):
		response.Error(
			c,
			http.StatusNotFound,
			"Role permission assignment not found",
		)

	case errors.Is(err, gorm.ErrRecordNotFound):
		response.Error(
			c,
			http.StatusNotFound,
			"Data not found",
		)

	default:
		_ = c.Error(err)
		response.Error(
			c,
			http.StatusInternalServerError,
			"Internal server error",
		)
	}
}
