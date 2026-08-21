// Package middleware 负责 Gin 中间件，每个文件单一职责。
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/utils"
)

// ContextKey 上下文存储键，集中定义避免散落字符串。
const (
	ContextUserID = "userID"
	ContextAuth   = "auth"
)

// JWTAuth JWT 认证中间件，职责单一：校验 token 并把 userID 注入上下文。
// 不关心用户是否存在（由 service 层校验），仅做 token 合法性校验。
func JWTAuth(jwt *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			utils.FailUnauthorized(c, "缺少认证 token")
			c.Abort()
			return
		}
		claims, err := jwt.Parse(token)
		if err != nil {
			if err == utils.ErrTokenExpired {
				utils.Fail(c, http.StatusUnauthorized, utils.CodeUnauthorized, "token 已过期，请重新登录")
			} else {
				utils.FailUnauthorized(c, "认证失败，请重新登录")
			}
			c.Abort()
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Next()
	}
}

// extractToken 从 Authorization 头或 query 的 token 字段提取 Bearer token。
func extractToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if auth != "" {
		// 支持 "Bearer xxx" 与裸 token 两种
		if strings.HasPrefix(auth, "Bearer ") {
			return strings.TrimPrefix(auth, "Bearer ")
		}
		return auth
	}
	// 兜底：部分页面流式下载/导出场景用 query
	return c.Query("token")
}
