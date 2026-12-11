package activity_log

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewHandler(NewService(NewRepository(db)))
	canRead := middleware.RequirePermission(db, "activity_log.read")

	routes := router.Group("/activity-logs", middleware.Authenticate(db, []byte(cfg.JWT.Secret)))
	routes.GET("/me", handler.GetMine)
	routes.GET("", canRead, handler.GetAll)
	routes.GET("/:id", canRead, handler.GetByID)
}
