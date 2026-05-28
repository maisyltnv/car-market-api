package middleware

import (
	"strings"

	"github.com/carmarket/api/pkg/jwt"
	"github.com/carmarket/api/pkg/response"
	"github.com/gin-gonic/gin"
)

const ContextUserKey = "auth_claims"

// AuthMiddleware validates JWT Bearer tokens.
func AuthMiddleware(jwtMgr *jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			response.Unauthorized(c, "missing or invalid authorization header")
			c.Abort()
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := jwtMgr.ValidateToken(token)
		if err != nil {
			response.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}
		c.Set(ContextUserKey, claims)
		c.Next()
	}
}

// RequireRoles restricts access to specific roles.
func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool)
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		val, exists := c.Get(ContextUserKey)
		if !exists {
			response.Unauthorized(c, "unauthorized")
			c.Abort()
			return
		}
		claims := val.(*jwt.Claims)
		if !allowed[claims.Role] {
			response.Fail(c, 403, "FORBIDDEN", "insufficient permissions", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
