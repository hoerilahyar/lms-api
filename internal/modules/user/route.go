package user

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(NewRepository(db)))

	routes := router.Group("/users", middleware.Authenticate(db, []byte(cfg.JWT.Secret)))

	routes.GET("/profile", handler.GetProfile)
	routes.GET("", middleware.RequirePermission(db, "user.read"), handler.GetAll)
	routes.GET("/:id", middleware.RequirePermission(db, "user.read"), handler.GetByID)
	routes.POST("", middleware.RequirePermission(db, "user.create"), handler.Create)
	routes.PUT("/:id", middleware.RequirePermission(db, "user.update"), handler.Update)
	routes.DELETE("/:id", middleware.RequirePermission(db, "user.delete"), handler.Delete)
}
