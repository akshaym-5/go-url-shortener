package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// Simple token bucket per IP using Redis INCR with expiry
func RateLimit(rdb *redis.Client, limitPerMin int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.Background()
		ip := c.ClientIP()
		key := "rl:" + ip + ":" + time.Now().Format("200601021504") // minute precision
		val, err := rdb.Incr(ctx, key).Result()
		if err == nil {
			if val == 1 {
				rdb.Expire(ctx, key, time.Minute)
			}
			if val > int64(limitPerMin) {
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
