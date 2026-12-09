package middleware

import "github.com/gin-gonic/gin"

type SecurityConfig struct {
	FrameOptions          string
	ContentTypeOptions    string
	ReferrerPolicy        string
	ContentSecurityPolicy string
}

func SecurityHeaders(cfg SecurityConfig) gin.HandlerFunc {
	if cfg.FrameOptions == "" {
		cfg.FrameOptions = "DENY"
	}
	if cfg.ContentTypeOptions == "" {
		cfg.ContentTypeOptions = "nosniff"
	}
	if cfg.ReferrerPolicy == "" {
		cfg.ReferrerPolicy = "strict-origin-when-cross-origin"
	}

	return func(c *gin.Context) {
		c.Header("X-Frame-Options", cfg.FrameOptions)
		c.Header("X-Content-Type-Options", cfg.ContentTypeOptions)
		c.Header("Referrer-Policy", cfg.ReferrerPolicy)
		c.Header("X-XSS-Protection", "0")
		if cfg.ContentSecurityPolicy != "" {
			c.Header("Content-Security-Policy", cfg.ContentSecurityPolicy)
		}
		c.Next()
	}
}
