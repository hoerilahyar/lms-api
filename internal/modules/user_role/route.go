package user_role

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(NewRepository(db)))

	routes := router.Group("/users/:id/roles", middleware.Authenticate(db, []byte(cfg.JWT.Secret)))
	routes.GET("", middleware.RequirePermission(db, "user.read"), handler.List)
	routes.PUT("", middleware.RequirePermission(db, "user.role.manage"), handler.Replace)
	routes.DELETE("/:role_id", middleware.RequirePermission(db, "user.role.manage"), handler.Remove)
}
