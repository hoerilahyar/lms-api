package role_permission

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(NewRepository(db)))

	routes := router.Group("/roles/:id/permissions", middleware.Authenticate(db, []byte(cfg.JWT.Secret)), middleware.RequirePermission(db, "role.permission.manage"))
	routes.POST("/:permission_id", handler.Assign)
	routes.DELETE("/:permission_id", handler.Revoke)
}
