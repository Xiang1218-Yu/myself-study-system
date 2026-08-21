package main

import (
	"github.com/tog/skill-tracker/internal/config"
	"github.com/tog/skill-tracker/internal/handler"
	"github.com/tog/skill-tracker/internal/repository"
	"github.com/tog/skill-tracker/internal/router"
	"github.com/tog/skill-tracker/internal/service"
	"github.com/tog/skill-tracker/internal/utils"
	"github.com/tog/skill-tracker/internal/web"
	"gorm.io/gorm"
)

// buildDeps 装配所有依赖。单一职责：构造 repository → service → handler 链路。
// 依赖方向单向向下：repo 不依赖 service，service 不依赖 handler。
// 集中在此，使 main 保持简洁，也便于测试时替换任一层。
func buildDeps(cfg *config.Config, db *gorm.DB) router.Deps {
	// --- repository 层（数据访问）---
	userRepo := repository.NewUserRepository(db)
	treeRepo := repository.NewSkillTreeRepository(db)
	nodeRepo := repository.NewNodeRepository(db)
	logRepo := repository.NewLogRepository(db)
	goalRepo := repository.NewGoalRepository(db)

	// --- 基础设施：JWT ---
	jwtMgr := utils.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpireHours, cfg.JWT.Issuer)

	// --- service 层（业务逻辑）---
	authSvc := service.NewAuthService(userRepo, jwtMgr)
	statsSvc := service.NewStatsService(treeRepo, nodeRepo, logRepo)
	treeSvc := service.NewTreeService(treeRepo, nodeRepo, logRepo)
	logSvc := service.NewLogService(logRepo, nodeRepo, treeRepo)
	goalSvc := service.NewGoalService(goalRepo, nodeRepo, treeRepo)
	exportSvc := service.NewExportService(treeRepo, nodeRepo, logRepo, statsSvc)

	// --- handler 层（HTTP 适配）---
	return router.Deps{
		Auth:   handler.NewAuthHandler(authSvc),
		Tree:   handler.NewTreeHandler(treeSvc),
		Log:    handler.NewLogHandler(logSvc),
		Goal:   handler.NewGoalHandler(goalSvc),
		Stats:  handler.NewStatsHandler(statsSvc),
		Export: handler.NewExportHandler(exportSvc),
		JWT:    jwtMgr,
		Page:   web.NewPageController(),
	}
}
