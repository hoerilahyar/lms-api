package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(
	r *gin.RouterGroup,
	db *gorm.DB,
	cfg *config.Config,
) {
	repo := NewRepository(db)

	service := NewService(
		repo,
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpire,
		cfg.JWT.RefreshTokenExpire,
	)

	handler := NewHandler(service)

	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/login", handler.Login)
		authRoutes.POST("/refresh", handler.Refresh)

		// Logout membutuhkan access token yang valid.
		authRoutes.POST(
			"/logout",
			middleware.AuthMiddleware([]byte(cfg.JWT.Secret)),
			handler.Logout,
		)
	}
}
