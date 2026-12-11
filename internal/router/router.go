package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/database"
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
		middleware.CORS(middleware.CORSConfig{
			AllowedOrigins:   cfg.CORS.AllowedOrigins,
			AllowedMethods:   cfg.CORS.AllowedMethods,
			AllowedHeaders:   cfg.CORS.AllowedHeaders,
			AllowCredentials: cfg.CORS.AllowCredentials,
		}),
	)

	// Disable trusted proxies unless explicitly configured
	_ = r.SetTrustedProxies(nil)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		status, dbStatus, code := "ok", "connected", http.StatusOK

		if err := database.CheckPostgres(db); err != nil {
			status, dbStatus, code = "unavailable", "disconnected", http.StatusServiceUnavailable
		}

		c.JSON(code, gin.H{
			"status":   status,
			"service":  cfg.App.Name,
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
