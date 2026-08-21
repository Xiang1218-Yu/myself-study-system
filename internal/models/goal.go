package models

import "time"

// Goal 学习目标表，对应文档 5.5。
type Goal struct {
	Base
	UserID      string     `gorm:"type:varchar(36);index;not null" json:"user_id"`
	Title       string     `gorm:"type:varchar(100);not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	TargetDate  *time.Time `gorm:"type:date" json:"target_date"` // nil 表示无截止
	Status      string     `gorm:"type:varchar(20);default:'active'" json:"status"`
	NodeIDs     []string   `gorm:"-" json:"node_ids,omitempty"` // 不入库，由 goal_nodes 维护
	OwnerHint   string     `gorm:"-" json:"owner_hint,omitempty"`
}

// OwnedBy reports whether this goal belongs to the supplied user.
func (g Goal) OwnedBy(userID string) bool {
	return g.UserID == userID
}

func (Goal) TableName() string { return "goals" }

// GoalNode 目标-节点关联表，对应文档 5.6。联合主键。
type GoalNode struct {
	GoalID string `gorm:"type:varchar(36);primaryKey" json:"goal_id"`
	NodeID string `gorm:"type:varchar(36);primaryKey" json:"node_id"`
}

func (GoalNode) TableName() string { return "goal_nodes" }
