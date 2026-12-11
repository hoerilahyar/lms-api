package role

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(NewRepository(db)))

	routes := router.Group("/roles", middleware.Authenticate(db, []byte(cfg.JWT.Secret)))
	routes.GET("", middleware.RequirePermission(db, "role.read"), handler.GetAll)
	routes.GET("/:id", middleware.RequirePermission(db, "role.read"), handler.GetByID)
	routes.POST("", middleware.RequirePermission(db, "role.create"), handler.Create)
	routes.PUT("/:id", middleware.RequirePermission(db, "role.update"), handler.Update)
	routes.DELETE("/:id", middleware.RequirePermission(db, "role.delete"), handler.Delete)
}
