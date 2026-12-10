package user_permission_override

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	h := NewHandler(NewService(NewRepository(db)))

	router.Use(middleware.AuthMiddleware([]byte(cfg.JWT.Secret)))

	routes := router.Group("/users/:id/permission-overrides")

	routes.GET("", middleware.RequirePermission(db, "user.read"), h.List)
	routes.PUT("", middleware.RequirePermission(db, "user.permission.manage"), h.Replace)
	routes.DELETE("/:permission_id", middleware.RequirePermission(db, "user.permission.manage"), h.Delete)
}
