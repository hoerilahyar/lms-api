package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/pkg/response"
	"gorm.io/gorm"
)

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get(UserRolesKey)
		if !exists {
			response.Error(c, http.StatusForbidden, "Access denied")
			c.Abort()
			return
		}

		roles, ok := value.([]string)
		if !ok {
			response.Error(c, http.StatusForbidden, "Invalid user roles")
			c.Abort()
			return
		}

		for _, userRole := range roles {
			for _, allowedRole := range allowedRoles {
				if userRole == allowedRole || userRole == "*" {
					c.Next()
					return
				}
			}
		}

		response.Error(c, http.StatusForbidden, "Insufficient role")
		c.Abort()
	}
}

func RequirePermission(db *gorm.DB, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get(UserIDKey)

		if !exists || value == nil {
			response.Error(c, http.StatusUnauthorized, "User identity not found")
			c.Abort()
			return
		}

		userID, ok := value.(uint64)
		if !ok || userID == 0 {
			response.Error(c, http.StatusUnauthorized, "Invalid user identity")
			c.Abort()
			return
		}

		// 1. Check user permission override.
		var override struct {
			Effect string
		}

		err := db.Table("user_permission_overrides AS upo").
			Select("upo.effect").
			Joins("JOIN permissions p ON p.id = upo.permission_id").
			Where(
				"upo.user_id = ? AND p.code = ?",
				userID,
				permission,
			).
			Take(&override).Error

		if err == nil {
			switch override.Effect {
			case "deny":
				response.Error(
					c,
					http.StatusForbidden,
					"Insufficient permission",
				)
				c.Abort()
				return

			case "allow":
				c.Next()
				return
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(
				c,
				http.StatusInternalServerError,
				"Failed to check permission",
			)
			c.Abort()
			return
		}

		// 2. Check permission inherited from user's roles.
		var count int64

		err = db.Table("user_roles AS ur").
			Joins("JOIN role_permissions rp ON rp.role_id = ur.role_id").
			Joins("JOIN permissions p ON p.id = rp.permission_id").
			Where(
				"ur.user_id = ? AND p.code = ?",
				userID,
				permission,
			).
			Count(&count).Error

		if err != nil {
			response.Error(
				c,
				http.StatusInternalServerError,
				"Failed to check role permission",
			)
			c.Abort()
			return
		}

		if count > 0 {
			c.Next()
			return
		}

		// 3. No permission found.
		response.Error(
			c,
			http.StatusForbidden,
			"Insufficient permission",
		)
		c.Abort()
	}
}
