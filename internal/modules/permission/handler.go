package permission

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

// POST /permissions
func (h *Handler) Create(c *gin.Context) {
	var req CreatePermissionRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Create(req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "Permission created successfully", result)
}

// GET /permissions
func (h *Handler) GetAll(c *gin.Context) {
	result, err := h.service.GetAll()
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Permissions retrieved successfully", result)
}

// GET /permissions/:id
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

	response.OK(c, "Permission retrieved successfully", result)
}

// PUT /permissions/:id
func (h *Handler) Update(c *gin.Context) {
	id, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	var req UpdatePermissionRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Update(id, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Permission updated successfully", result)
}

// DELETE /permissions/:id
func (h *Handler) Delete(c *gin.Context) {
	id, ok := httpx.ParamID(c, "id")
	if !ok {
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Permission deleted successfully", nil)
}
