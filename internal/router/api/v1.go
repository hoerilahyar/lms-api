package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RoutesV1(r *gin.RouterGroup, db *gorm.DB) {
	// Auth Module
	// registerAuthRoutes(r, db)

	// User Module
	// registerUserRoutes(r, db)
}
