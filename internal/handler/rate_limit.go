package handler

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	windowStart time.Time
	count       int
}

type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	clients map[string]rateLimitEntry
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:   limit,
		window:  window,
		clients: make(map[string]rateLimitEntry),
	}
}

func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()
		r.mu.Lock()
		entry, exists := r.clients[ip]
		if !exists || now.Sub(entry.windowStart) >= r.window {
			r.clients[ip] = rateLimitEntry{
				windowStart: now,
				count:       1,
			}
			r.mu.Unlock()

			c.Next()
			return
		}
		if entry.count >= r.limit {
			r.mu.Unlock()

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}
		entry.count++
		r.clients[ip] = entry
		r.mu.Unlock()
		c.Next()
	}
}
