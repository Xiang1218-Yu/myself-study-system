// Package main 是程序入口，单一职责：依赖装配与服务启动。
// 遵循 SRP：main 只负责「组装与生命周期管理」，业务逻辑分布在 service/handler/repository 等层。
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/config"
	"github.com/tog/skill-tracker/internal/database"
	"github.com/tog/skill-tracker/internal/logger"
	"github.com/tog/skill-tracker/internal/router"
	"github.com/tog/skill-tracker/internal/web"
	"go.uber.org/zap"
)

func main() {
	// 1. 加载配置
	cfg, err := config.Load()
	if err != nil {
		panic("加载配置失败: " + err.Error())
	}

	// 2. 初始化日志
	logger.Init(os.Getenv("APP_ENV") != "production")
	defer logger.Sync()

	// 3. 连接数据库并迁移
	db, err := database.New(&cfg.Database)
	if err != nil {
		logger.L().Fatal("数据库初始化失败", zap.Error(err))
	}

	// 4. 组装依赖（repository → service → handler）
	deps := buildDeps(cfg, db)

	// 5. 构建路由
	gin.SetMode(gin.ReleaseMode)
	engine := router.New(deps)

	// 6. 加载页面模板
	web.LoadTemplates(engine, "web/templates")

	// 7. 启动 HTTP 服务（支持优雅关闭）
	srv := &http.Server{
		Addr:         cfg.ServerAddr(),
		Handler:      engine,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}
	go func() {
		logger.L().Info("服务启动", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.L().Fatal("服务异常", zap.Error(err))
		}
	}()

	// 8. 等待中断信号，优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.L().Info("正在关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.L().Error("强制关闭", zap.Error(err))
	}
	logger.L().Info("服务已停止")
}
