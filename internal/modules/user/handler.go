package user

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"github.com/hoerilahyar/lms-api/pkg/response"
	"gorm.io/gorm"
)

type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{s: s}
}

// POST /users
func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(
			c,
			http.StatusBadRequest,
			"Invalid request",
			err.Error(),
		)
		return
	}

	result, err := h.s.Create(req)
	if err != nil {
		h.fail(c, err)
		return
	}

	response.Success(
		c,
		http.StatusCreated,
		"User created successfully",
		result,
	)
}

// GET /users
func (h *Handler) GetAll(c *gin.Context) {
	result, err := h.s.GetAll()
	if err != nil {
		h.fail(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Users retrieved successfully",
		result,
	)
}

// GET /users/me
func (h *Handler) GetProfile(c *gin.Context) {
	userID, ok := uid(c)
	if !ok {
		return
	}

	result, err := h.s.Get(userID)
	if err != nil {
		h.fail(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"Profile retrieved successfully",
		result,
	)
}

// GET /users/:id
func (h *Handler) Get(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}

	result, err := h.s.Get(id)
	if err != nil {
		h.fail(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"User retrieved successfully",
		result,
	)
}

// PUT /users/:id
func (h *Handler) Update(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}

	var req UpdateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(
			c,
			http.StatusBadRequest,
			"Invalid request",
			err.Error(),
		)
		return
	}

	result, err := h.s.Update(id, req)
	if err != nil {
		h.fail(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"User updated successfully",
		result,
	)
}

// DELETE /users/:id
func (h *Handler) Delete(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}

	if err := h.s.Delete(id); err != nil {
		h.fail(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		"User deleted successfully",
		nil,
	)
}

// Get User ID from JWT context.
func uid(c *gin.Context) (uint64, bool) {
	value, exists := c.Get(middleware.UserIDKey)

	if !exists || value == nil {
		response.Error(
			c,
			http.StatusUnauthorized,
			"User identity not found",
		)
		c.Abort()
		return 0, false
	}

	userID, ok := value.(uint64)
	if !ok || userID == 0 {
		response.Error(
			c,
			http.StatusUnauthorized,
			"Invalid user identity",
		)
		c.Abort()
		return 0, false
	}

	return userID, true
}

// Get User ID from URL parameter.
func paramID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)

	if err != nil || id == 0 {
		response.Error(
			c,
			http.StatusBadRequest,
			"Invalid user ID",
		)
		return 0, false
	}

	return id, true
}

func (h *Handler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound),
		errors.Is(err, gorm.ErrRecordNotFound):

		response.Error(
			c,
			http.StatusNotFound,
			"User not found",
		)

	case errors.Is(err, ErrEmailExists):

		response.Error(
			c,
			http.StatusConflict,
			err.Error(),
		)

	default:

		response.Error(
			c,
			http.StatusInternalServerError,
			"Internal server error",
		)
	}
}
