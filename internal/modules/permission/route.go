package permission

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(NewRepository(db)))

	routes := router.Group("/permissions", middleware.Authenticate(db, []byte(cfg.JWT.Secret)))
	routes.GET("", middleware.RequirePermission(db, "permission.read"), handler.GetAll)
	routes.GET("/:id", middleware.RequirePermission(db, "permission.read"), handler.GetByID)
	routes.POST("", middleware.RequirePermission(db, "permission.create"), handler.Create)
	routes.PUT("/:id", middleware.RequirePermission(db, "permission.update"), handler.Update)
	routes.DELETE("/:id", middleware.RequirePermission(db, "permission.delete"), handler.Delete)
}
