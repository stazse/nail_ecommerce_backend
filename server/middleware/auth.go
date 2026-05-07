package middleware

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

// AuthMiddleware 简单的认证中间件示例，这里仅作演示，实际应使用JWT等
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 这里可以添加认证逻辑，如检查JWT令牌
        // 简单示例，假设请求头中有 "Authorization: valid_token" 则通过
        if c.GetHeader("Authorization")!= "valid_token" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
            c.Abort()
            return
        }
        c.Next()
    }
}