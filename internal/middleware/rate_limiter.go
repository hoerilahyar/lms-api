package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/pkg/apperror"
	"github.com/hoerilahyar/lms-api/pkg/response"
)

type rateEntry struct {
	windowStart time.Time
	count       int
	lastSeen    time.Time
}

type RateLimitConfig struct {
	Limit  int
	Window time.Duration
}

type rateLimiter struct {
	mu      sync.Mutex
	entries map[string]*rateEntry
	cfg     RateLimitConfig
}

func RateLimiter(cfg RateLimitConfig) gin.HandlerFunc {
	if cfg.Limit <= 0 {
		cfg.Limit = 60
	}
	if cfg.Window <= 0 {
		cfg.Window = time.Minute
	}

	limiter := &rateLimiter{
		entries: make(map[string]*rateEntry),
		cfg:     cfg,
	}

	// Periodically remove inactive client entries.
	go func() {
		ticker := time.NewTicker(cfg.Window)
		defer ticker.Stop()
		for range ticker.C {
			limiter.cleanup()
		}
	}()

	return func(c *gin.Context) {
		now := time.Now()
		key := c.ClientIP()

		limiter.mu.Lock()
		entry, exists := limiter.entries[key]
		if !exists || now.Sub(entry.windowStart) >= cfg.Window {
			entry = &rateEntry{windowStart: now}
			limiter.entries[key] = entry
		}
		entry.lastSeen = now
		entry.count++
		count := entry.count
		limiter.mu.Unlock()

		remaining := cfg.Limit - count
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Limit", itoa(cfg.Limit))
		c.Header("X-RateLimit-Remaining", itoa(remaining))

		if count > cfg.Limit {
			c.Header("Retry-After", itoa(int(cfg.Window.Seconds())))
			response.Error(c, apperror.ErrTooManyRequests)
			return
		}
		c.Next()
	}
}

func (l *rateLimiter) cleanup() {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, entry := range l.entries {
		if now.Sub(entry.lastSeen) > 2*l.cfg.Window {
			delete(l.entries, key)
		}
	}
}
