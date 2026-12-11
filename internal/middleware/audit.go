package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/hoerilahyar/lms-api/internal/audit"
)

// AuditContext attaches the request origin to the context. It is applied after RequestID;
// the user identity is populated subsequently by Authenticate.
func AuditContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		actor := &audit.Actor{
			IPAddress: c.ClientIP(),
			UserAgent: c.Request.UserAgent(),
			Method:    c.Request.Method,
			Path:      c.Request.URL.Path,
			RequestID: c.GetString(RequestIDKey),
		}
		c.Request = c.Request.WithContext(audit.WithActor(c.Request.Context(), actor))
		c.Next()
	}
}
