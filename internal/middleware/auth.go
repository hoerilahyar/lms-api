package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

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

func AuthMiddleware(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")

		if tokenString == "" {
			response.Error(
				c,
				http.StatusUnauthorized,
				"Authorization token is required",
			)
			c.Abort()
			return
		}

		const prefix = "Bearer "

		if len(tokenString) <= len(prefix) ||
			tokenString[:len(prefix)] != prefix {
			response.Error(
				c,
				http.StatusUnauthorized,
				"Invalid authorization format",
			)
			c.Abort()
			return
		}

		tokenString = tokenString[len(prefix):]

		claims := &AccessClaims{}

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			func(token *jwt.Token) (interface{}, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrSignatureInvalid
				}

				return secret, nil
			},
		)

		if err != nil || !token.Valid {
			response.Error(
				c,
				http.StatusUnauthorized,
				"Invalid or expired token",
			)
			c.Abort()
			return
		}

		if claims.UserID == 0 {
			response.Error(
				c,
				http.StatusUnauthorized,
				"Invalid user identity",
			)
			c.Abort()
			return
		}

		// Store authenticated identity in Gin context.
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserEmailKey, claims.Subject)
		c.Set(UserRolesKey, claims.Roles)
		c.Set(PermissionsKey, claims.Permissions)

		c.Next()
	}
}
