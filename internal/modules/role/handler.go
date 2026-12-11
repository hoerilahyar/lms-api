package role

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

// POST /roles
func (h *Handler) Create(c *gin.Context) {
	var req CreateRoleRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Create(req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "Role created successfully", result)
}

// GET /roles
func (h *Handler) GetAll(c *gin.Context) {
	result, err := h.service.GetAll()
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Roles retrieved successfully", result)
}

// GET /roles/:id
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

	response.OK(c, "Role retrieved successfully", result)
}

// PUT /roles/:id
func (h *Handler) Update(c *gin.Context) {
	id, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	var req UpdateRoleRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Update(id, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Role updated successfully", result)
}

// DELETE /roles/:id
func (h *Handler) Delete(c *gin.Context) {
	id, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Role deleted successfully", nil)
}
