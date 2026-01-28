package api

import (
	"github.com/gin-gonic/gin"
)

// AuthMiddleware 简单的认证中间件
// TODO: 实现完整的Session管理
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 临时实现：从Header获取角色
		// 生产环境应该使用Session或JWT
		userRole := c.GetHeader("X-User-Role")
		if userRole == "" {
			userRole = "admin" // 默认为管理员
		}

		c.Set("user_role", userRole)
		c.Next()
	}
}

// CORSMiddleware CORS中间件
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-User-Role")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
