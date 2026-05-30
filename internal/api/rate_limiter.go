package api

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	limits = make(map[string][]time.Time)
	mu     sync.Mutex
)

func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		identifier := c.GetHeader("X-Public-ID")
		if identifier == "" {
			identifier = c.ClientIP()
		}

		mu.Lock()
		defer mu.Unlock()

		now := time.Now()
		var valid []time.Time

		for _, t := range limits[identifier] {
			if now.Sub(t) < window {
				valid = append(valid, t)
			}
		}

		limits[identifier] = valid

		if len(valid) >= maxRequests {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Siuuu down! Rate limit exceeded."})
			c.Abort()
			return
		}

		limits[identifier] = append(limits[identifier], now)
		c.Next()
	}
}
