package user_permission

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	h := NewHandler(NewService(NewRepository(db)))

	router.Use(middleware.AuthMiddleware([]byte(cfg.JWT.Secret)))

	router.GET("/users/:id/permissions", middleware.RequirePermission(db, "user.read"), h.Get)
}
