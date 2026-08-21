// Package database 负责数据库连接与表结构迁移，职责单一：只管建连与建表，不含业务逻辑。
package database

import (
	"fmt"

	"github.com/tog/skill-tracker/internal/config"
	"github.com/tog/skill-tracker/internal/logger"
	"github.com/tog/skill-tracker/internal/models"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// New 根据配置创建 GORM 连接并执行自动迁移。单一职责：建连 + 迁移。
func New(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	db, err := open(cfg)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}
	logger.L().Info("数据库连接成功",
		zap.String("type", cfg.Type), zap.String("dsn", cfg.DSN))
	return db, nil
}

// open 根据 type 选择驱动建立连接。
func open(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		Logger:                                   gormlogger.Default.LogMode(gormlogger.Warn),
		DisableForeignKeyConstraintWhenMigrating: true, // 关闭外键约束，用 ParentID 软关联便于跨树移动与软删除
	}
	switch cfg.Type {
	case "sqlite":
		return gorm.Open(sqlite.Open(cfg.DSN), gormCfg)
	case "postgres":
		return gorm.Open(postgres.Open(cfg.DSN), gormCfg)
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", cfg.Type)
	}
}

// migrate 注册所有模型并自动迁移，集中管理避免散落。
func migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.SkillTree{},
		&models.SkillNode{},
		&models.LearningLog{},
		&models.Goal{},
		&models.GoalNode{},
	)
}
