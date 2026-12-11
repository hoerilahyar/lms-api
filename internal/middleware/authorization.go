package middleware

import (
	"slices"

	"github.com/hoerilahyar/lms-api/internal/audit"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/hoerilahyar/lms-api/internal/rbac"
	"github.com/hoerilahyar/lms-api/pkg/apperror"
	"github.com/hoerilahyar/lms-api/pkg/response"
)

// RequireRole is placed after Authenticate.
func RequireRole(allowed ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, role := range c.GetStringSlice(UserRolesKey) {
			if slices.Contains(allowed, role) {
				c.Next()
				return
			}
		}
		response.Error(c, apperror.ErrForbidden)
	}
}

// RequirePermission is placed after Authenticate.
func RequirePermission(db *gorm.DB, code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, err := rbac.Has(db, c.GetUint64(UserIDKey), code)
		if err != nil {
			response.Error(c, err)
			return
		}
		if !allowed {
			audit.Record(db.WithContext(c.Request.Context()), audit.Entry{
				Action:      audit.ActionAccessDenied,
				Description: "Missing permission: " + code,
			})
			response.Error(c, apperror.ErrPermissionDenied)
			return
		}
		c.Next()
	}
}
