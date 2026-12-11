package middleware

import (
	"strings"

	"github.com/hoerilahyar/lms-api/internal/audit"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"github.com/hoerilahyar/lms-api/pkg/apperror"
	"github.com/hoerilahyar/lms-api/pkg/response"
)

const (
	UserIDKey      = "user_id"
	UserEmailKey   = "user_email"
	UserRolesKey   = "roles"
	PermissionsKey = "permissions"
)

type AccessClaims struct {
	UserID      uint64   `json:"user_id"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
}

// Authenticate validates the access token and ensures the user is still active,
// so that users who have been disabled or deleted immediately lose access.
func Authenticate(db *gorm.DB, secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found || raw == "" {
			response.Error(c, apperror.ErrUnauthorized)
			return
		}

		claims, err := parseAccessToken(raw, secret)
		if err != nil {
			response.Error(c, apperror.ErrInvalidToken)
			return
		}

		var count int64
		if err := db.Table("users").
			Where("id = ? AND is_active AND deleted_at IS NULL", claims.UserID).
			Count(&count).Error; err != nil {
			response.Error(c, err)
			return
		}
		if count == 0 {
			response.Error(c, apperror.ErrUnauthorized.WithMessage("User account is not active"))
			return
		}

		c.Set(UserIDKey, claims.UserID)
		c.Set(UserEmailKey, claims.Subject)
		c.Set(UserRolesKey, claims.Roles)
		c.Set(PermissionsKey, claims.Permissions)

		if actor := audit.ActorFrom(c.Request.Context()); actor != nil {
			actor.UserID, actor.Email = claims.UserID, claims.Subject
		}

		c.Next()
	}
}

func parseAccessToken(raw string, secret []byte) (*AccessClaims, error) {
	claims := &AccessClaims{}

	_, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if claims.UserID == 0 {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}
