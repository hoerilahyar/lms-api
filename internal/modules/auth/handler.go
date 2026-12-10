package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	apiresponse "github.com/hoerilahyar/lms-api/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// POST /auth/login
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.ValidationError(
			c,
			http.StatusBadRequest,
			"Validation failed",
			gin.H{"body": err.Error()},
		)
		return
	}

	result, err := h.service.Login(req)
	if err != nil {
		h.handleAuthError(c, err)
		return
	}

	apiresponse.Success(
		c,
		http.StatusOK,
		"Login successful",
		result,
	)
}

// POST /auth/refresh
func (h *Handler) Refresh(c *gin.Context) {
	var req RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.ValidationError(
			c,
			http.StatusBadRequest,
			"Validation failed",
			gin.H{"body": err.Error()},
		)
		return
	}

	result, err := h.service.Refresh(req.RefreshToken)
	if err != nil {
		h.handleAuthError(c, err)
		return
	}

	apiresponse.Success(
		c,
		http.StatusOK,
		"Token refreshed successfully",
		result,
	)
}

// POST /auth/logout
func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.ValidationError(
			c,
			http.StatusBadRequest,
			"Validation failed",
			gin.H{"body": err.Error()},
		)
		return
	}

	if err := h.service.Logout(req.RefreshToken); err != nil {
		h.handleAuthError(c, err)
		return
	}

	apiresponse.Success(
		c,
		http.StatusOK,
		"Logout successful",
		nil,
	)
}

func (h *Handler) handleAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		apiresponse.Error(
			c,
			http.StatusUnauthorized,
			"Invalid email or password",
		)

	case errors.Is(err, ErrInvalidToken):
		apiresponse.Error(
			c,
			http.StatusUnauthorized,
			"Invalid or expired refresh token",
		)

	case errors.Is(err, ErrInactiveUser):
		apiresponse.Error(
			c,
			http.StatusForbidden,
			"User account is inactive",
		)

	case errors.Is(err, gorm.ErrRecordNotFound):
		apiresponse.Error(
			c,
			http.StatusNotFound,
			"Resource not found",
		)

	default:
		apiresponse.Error(
			c,
			http.StatusInternalServerError,
			"Internal server error",
		)
	}
}
