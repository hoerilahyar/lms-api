package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/middleware"
	apiv1 "github.com/hoerilahyar/lms-api/internal/router/api"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.New()

	// Global middleware
	r.Use(
		middleware.Recovery(),
		middleware.RequestID(),
		middleware.RequestLogger(),
		middleware.SecurityHeaders(
			middleware.SecurityConfig{},
		),
		middleware.CORS(
			middleware.CORSConfig{
				AllowedOrigins: []string{
					"http://localhost:3000",
				},
				AllowedMethods: []string{
					"GET", "POST", "PUT",
					"PATCH", "DELETE", "OPTIONS",
				},
				AllowedHeaders: []string{
					"Authorization",
					"Content-Type",
					"X-Request-ID",
					"Idempotency-Key",
				},
				AllowCredentials: true,
			},
		),
	)

	// Disable trusted proxies unless explicitly configured
	_ = r.SetTrustedProxies(nil)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()

		dbStatus := "connected"
		statusCode := 200

		if err != nil || sqlDB.Ping() != nil {
			dbStatus = "disconnected"
			statusCode = 503
		}

		c.JSON(statusCode, gin.H{
			"status":   "ok",
			"service":  "lms-api",
			"database": dbStatus,
		})
	})

	// API Versioning
	api := r.Group("/api")
	{
		apiv1.RoutesV1(api.Group("/v1"), db, cfg)
	}

	return r
}
