package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"job-portal-backend/config"
	"job-portal-backend/internal/infrastructure/cache"
	"job-portal-backend/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

type RateLimitMiddleware struct {
	redis *cache.RedisClient
	cfg   *config.Config
}

func NewRateLimitMiddleware(redis *cache.RedisClient, cfg *config.Config) *RateLimitMiddleware {
	return &RateLimitMiddleware{redis: redis, cfg: cfg}
}

func (m *RateLimitMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.Background()
		ip := c.ClientIP()
		key := fmt.Sprintf("ratelimit:%s", ip)
		count, err := m.redis.Client.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}
		if count == 1 {
			m.redis.Client.Expire(ctx, key, m.cfg.RateLimitWindow)
		}
		if count > int64(m.cfg.RateLimitRequests) {
			response.Error(c, http.StatusTooManyRequests, "Rate limit exceeded")
			c.Abort()
			return
		}
		c.Next()
	}
}

var _ = time.Second