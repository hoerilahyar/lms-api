package api

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/modules/activity_log"
	"github.com/hoerilahyar/lms-api/internal/modules/auth"
	"github.com/hoerilahyar/lms-api/internal/modules/permission"
	"github.com/hoerilahyar/lms-api/internal/modules/role"
	"github.com/hoerilahyar/lms-api/internal/modules/role_permission"
	"github.com/hoerilahyar/lms-api/internal/modules/user"
	"github.com/hoerilahyar/lms-api/internal/modules/user_permission"
	"github.com/hoerilahyar/lms-api/internal/modules/user_permission_override"
	"github.com/hoerilahyar/lms-api/internal/modules/user_role"
	"gorm.io/gorm"
)

func RoutesV1(
	r *gin.RouterGroup,
	db *gorm.DB,
	cfg *config.Config) {

	auth.RegisterRoutes(r, db, cfg)
	activity_log.RegisterRoutes(r, db, cfg)

	role.RegisterRoutes(r, db, cfg)
	permission.RegisterRoutes(r, db, cfg)

	user.RegisterRoutes(r, db, cfg)
	user_role.RegisterRoutes(r, db, cfg)
	user_permission.RegisterRoutes(r, db, cfg)
	user_permission_override.RegisterRoutes(r, db, cfg)
	role_permission.RegisterRoutes(r, db, cfg)
}
