package auth

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(
		NewRepository(db),
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpire,
		cfg.JWT.RefreshTokenExpire,
	))

	// Limit password guessing attempts per IP.
	loginLimit := middleware.RateLimiter(middleware.RateLimitConfig{Limit: 10, Window: time.Minute})

	routes := router.Group("/auth")
	routes.POST("/login", loginLimit, handler.Login)
	routes.POST("/refresh", handler.Refresh)
	routes.POST("/logout", middleware.Authenticate(db, []byte(cfg.JWT.Secret)), handler.Logout)
}
