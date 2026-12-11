package user

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"github.com/hoerilahyar/lms-api/pkg/httpx"
	"github.com/hoerilahyar/lms-api/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// POST /users
func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Create(req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "User created successfully", result)
}

// GET /users
func (h *Handler) GetAll(c *gin.Context) {
	result, err := h.service.GetAll()
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Users retrieved successfully", result)
}

// GET /users/:id
func (h *Handler) GetByID(c *gin.Context) {
	id, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	result, err := h.service.GetByID(id)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "User retrieved successfully", result)
}

// PUT /users/:id
func (h *Handler) Update(c *gin.Context) {
	id, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	var req UpdateRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Update(id, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "User updated successfully", result)
}

// DELETE /users/:id
func (h *Handler) Delete(c *gin.Context) {
	id, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "User deleted successfully", nil)
}

// GET /users/profile
func (h *Handler) GetProfile(c *gin.Context) {
	result, err := h.service.GetByID(c.GetUint64(middleware.UserIDKey))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Profile retrieved successfully", result)
}
