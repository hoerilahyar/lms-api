package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/pkg/logger"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		fields := []any{
			"request_id", c.GetString(RequestIDKey),
			"method", c.Request.Method,
			"path", path,
			"status", c.Writer.Status(),
			"latency_ms", float64(latency.Microseconds()) / 1000,
			"client_ip", c.ClientIP(),
			"response_size", c.Writer.Size(),
		}
		if query != "" {
			fields = append(fields, "query", query)
		}

		if userID := c.GetUint64(UserIDKey); userID != 0 {
			fields = append(fields, "user_id", userID)
		}
		if len(c.Errors) > 0 {
			fields = append(fields, "error", c.Errors.String())
		}

		switch {
		case c.Writer.Status() >= 500:
			logger.Log.Error("HTTP request completed", fields...)
		case c.Writer.Status() >= 400:
			logger.Log.Warn("HTTP request completed", fields...)
		default:
			logger.Log.Info("HTTP request completed", fields...)
		}
	}
}
