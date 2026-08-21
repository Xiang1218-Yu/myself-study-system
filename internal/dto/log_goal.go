package dto

import "time"

// ---- 学习日志 ----

// CreateLogRequest 添加学习日志请求。
type CreateLogRequest struct {
	Hours   float64 `json:"hours" binding:"min=0,max=24"`
	Content string  `json:"content" binding:"max=5000"`
}

// LogResponse 学习日志响应。
type LogResponse struct {
	ID        string    `json:"id"`
	NodeID    string    `json:"node_id"`
	Hours     float64   `json:"hours"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// ---- 学习目标 ----

// CreateGoalRequest 创建目标请求。
type CreateGoalRequest struct {
	Title        string   `json:"title" binding:"required,max=100"`
	Description  string   `json:"description" binding:"max=2000"`
	TargetDate   string   `json:"target_date"` // RFC3339 date，如 2026-09-01
	NodeIDs      []string `json:"node_ids"`
	ReplaceNodes *bool    `json:"replace_nodes"`
}

// UpdateGoalRequest 更新目标请求（字段可选）。
type UpdateGoalRequest struct {
	Title        *string  `json:"title" binding:"omitempty,max=100"`
	Description  *string  `json:"description" binding:"omitempty,max=2000"`
	TargetDate   *string  `json:"target_date"`
	Status       *string  `json:"status" binding:"omitempty,max=20"`
	NodeIDs      []string `json:"node_ids"`
	ReplaceNodes *bool    `json:"replace_nodes"`
}

// GoalResponse 目标响应。
type GoalResponse struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	TargetDate  *string  `json:"target_date"`
	Status      string   `json:"status"`
	NodeIDs     []string `json:"node_ids"`
	// 进度：已完成节点数 / 关联节点总数
	Total      int `json:"total"`
	Completed  int `json:"completed"`
	Percentage int `json:"percentage"`
}
