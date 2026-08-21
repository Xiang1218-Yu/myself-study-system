// Package models 定义 GORM 实体，每个文件一个领域模型，仅含数据结构定义，不含业务逻辑。
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Base 包含所有表通用的字段：UUID 主键、创建/更新时间、软删除。
// 使用 UUID 而非自增，便于分布式与导出，符合文档 5.1 要求。
type Base struct {
	ID        string         `gorm:"type:varchar(36);primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate GORM 钩子：插入前生成 UUID。集中在此避免每个模型重复实现。
func (b *Base) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	return nil
}
