package user_permission_override

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(NewRepository(db)))

	routes := router.Group("/users/:id/permission-overrides", middleware.Authenticate(db, []byte(cfg.JWT.Secret)))
	routes.GET("", middleware.RequirePermission(db, "user.read"), handler.List)
	routes.PUT("", middleware.RequirePermission(db, "user.permission.manage"), handler.Replace)
	routes.DELETE("/:permission_id", middleware.RequirePermission(db, "user.permission.manage"), handler.Remove)
}
