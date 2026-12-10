package user_role

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	h := NewHandler(NewService(NewRepository(db)))

	router.Use(middleware.AuthMiddleware([]byte(cfg.JWT.Secret)))

	routes := router.Group("/users/:id/roles")

	routes.GET("", middleware.RequirePermission(db, "user.read"), h.Get)
	routes.PUT("", middleware.RequirePermission(db, "user.role.manage"), h.Replace)
	routes.DELETE("/:role_id", middleware.RequirePermission(db, "user.role.manage"), h.Remove)
}
