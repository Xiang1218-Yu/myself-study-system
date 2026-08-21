package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/logger"
	"github.com/tog/skill-tracker/internal/utils"
	"go.uber.org/zap"
)

// Logger 请求日志中间件，记录方法、路径、状态、耗时。单一职责：记录。
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		c.Next()
		logger.L().Info("http",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", c.Writer.Status()),
			zap.Int("size", c.Writer.Size()),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", c.ClientIP()),
		)
	}
}

// Recovery 捕获 panic 并记录，返回 500。单一职责：防崩溃。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.L().Error("panic recovered",
					zap.Any("error", rec),
					zap.String("path", c.Request.URL.Path),
					zap.Stack("stack"),
				)
				utils.FailInternal(c, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}
