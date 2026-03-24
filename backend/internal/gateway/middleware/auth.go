package middleware

import (
	"strings"

	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/emqx/dataops-backend/pkg/jwt"
	"github.com/gin-gonic/gin"
)

// Auth JWT 认证中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			httpresponse.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		// 提取 token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			httpresponse.Unauthorized(c, "invalid authorization header format")
			c.Abort()
			return
		}

		token := parts[1]
		claims, err := jwt.ParseToken(token)
		if err != nil {
			httpresponse.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		// 将用户信息存入 context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("user_role", claims.Role)

		c.Next()
	}
}

