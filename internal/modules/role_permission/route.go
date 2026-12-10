package role_permission

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(db)

	router.Use(middleware.AuthMiddleware([]byte(cfg.JWT.Secret)))

	router.POST(
		"/roles/:id/permissions/:permission_id",
		middleware.RequirePermission(db, "role.permission.manage"),
		handler.AssignPermission,
	)

	router.DELETE(
		"/roles/:id/permissions/:permission_id",
		middleware.RequirePermission(db, "role.permission.manage"),
		handler.RevokePermission,
	)
}
