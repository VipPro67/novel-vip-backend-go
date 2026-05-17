package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	rateLimitRequests = 100              // requests per window
	rateLimitWindow   = 60 * time.Second // window duration
)

// RateLimit applies a Redis-backed token-bucket rate limiter keyed by IP address.
func RateLimit(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rdb == nil {
			c.Next()
			return
		}

		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", ip)
		ctx := context.Background()

		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			// Redis failure — fail open (allow request)
			c.Next()
			return
		}

		if count == 1 {
			// First request in window — set TTL
			rdb.Expire(ctx, key, rateLimitWindow)
		}

		if count > rateLimitRequests {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success":    false,
				"message":    "Too many requests, please slow down",
				"statusCode": 429,
			})
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", rateLimitRequests))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", rateLimitRequests-count))
		c.Next()
	}
}
