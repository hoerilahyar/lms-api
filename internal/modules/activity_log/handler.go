package activity_log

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

// GET /activity-logs
func (h *Handler) GetAll(c *gin.Context) {
	filter, ok := bindFilter(c)
	if !ok {
		return
	}
	h.list(c, filter)
}

// GET /activity-logs/me
func (h *Handler) GetMine(c *gin.Context) {
	filter, ok := bindFilter(c)
	if !ok {
		return
	}
	filter.UserID = c.GetUint64(middleware.UserIDKey)
	h.list(c, filter)
}

// GET /activity-logs/:id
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

	response.OK(c, "Activity log retrieved successfully", result)
}

func (h *Handler) list(c *gin.Context, filter Filter) {
	items, meta, err := h.service.GetAll(filter)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "Activity logs retrieved successfully", items, meta)
}

func bindFilter(c *gin.Context) (Filter, bool) {
	var filter Filter
	if err := c.ShouldBindQuery(&filter); err != nil {
		response.ValidationError(c, gin.H{"query": err.Error()})
		return filter, false
	}
	return filter, true
}
