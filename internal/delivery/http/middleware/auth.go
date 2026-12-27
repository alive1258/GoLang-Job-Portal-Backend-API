package middleware

import (
	"strings"

	"job-portal-backend/config"
	"job-portal-backend/internal/pkg/jwt"
	"job-portal-backend/internal/pkg/response"
	"job-portal-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	cfg      *config.Config
	jwtMgr   *jwt.JWTManager
	userRepo repository.UserRepository
}

func NewAuthMiddleware(cfg *config.Config, userRepo repository.UserRepository) *AuthMiddleware {
	return &AuthMiddleware{
		cfg:      cfg,
		jwtMgr:   jwt.NewJWTManager(cfg.JWTSecret, cfg.JWTAccessExpiry, cfg.JWTRefreshExpiry),
		userRepo: userRepo,
	}
}

func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "Authorization header required")
			c.Abort()
			return
		}
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Unauthorized(c, "Invalid authorization format")
			c.Abort()
			return
		}
		claims, err := m.jwtMgr.ValidateToken(parts[1])
		if err != nil {
			response.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Next()
	}
}