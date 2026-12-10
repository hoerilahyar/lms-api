package user

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	router.Use(middleware.AuthMiddleware([]byte(cfg.JWT.Secret)))

	routes := router.Group("/users")

	// Profile
	routes.GET("/profile", handler.GetProfile)

	// User management
	routes.POST("", middleware.RequirePermission(db, "user.create"), handler.Create)
	routes.GET("", middleware.RequirePermission(db, "user.read"), handler.GetAll)
	routes.GET("/:id", middleware.RequirePermission(db, "user.read"), handler.Get)
	routes.PUT("/:id", middleware.RequirePermission(db, "user.update"), handler.Update)
	routes.DELETE("/:id", middleware.RequirePermission(db, "user.delete"), handler.Delete)
}
