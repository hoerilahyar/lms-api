package user_permission

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(NewRepository(db)))

	router.GET("/users/:id/permissions", middleware.Authenticate(db, []byte(cfg.JWT.Secret)), middleware.RequirePermission(db, "user.read"), handler.List)
}
