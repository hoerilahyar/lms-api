package middleware

import (
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/pkg/apperror"
	"github.com/hoerilahyar/lms-api/pkg/logger"
	"github.com/hoerilahyar/lms-api/pkg/response"
)

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		logger.Log.Error("HTTP panic recovered",
			"error", recovered,
			"request_id", c.GetString(RequestIDKey),
			"stack", string(debug.Stack()),
		)
		response.Error(c, apperror.ErrInternal)
	})
}
