package auth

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

// POST /auth/login
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Login(req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Login successful", result)
}

// POST /auth/refresh
func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshTokenRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	result, err := h.service.Refresh(req.RefreshToken)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Token refreshed successfully", result)
}

// POST /auth/logout
func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if !httpx.BindJSON(c, &req) {
		return
	}

	if err := h.service.Logout(c.GetUint64(middleware.UserIDKey), req.RefreshToken); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Logout successful", nil)
}
