// Package dto 定义接口的请求/响应数据传输对象，与持久化模型解耦。
// 单一职责：描述「进出 API 边界的数据形状」，不关心存储与业务规则。
package dto

// ---- 用户认证 ----

// RegisterRequest 注册请求。
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=64"`
	Name     string `json:"name" binding:"required,max=100"`
}

// LoginRequest 登录请求。
type LoginRequest struct {
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required"`
	SessionHours int    `json:"session_hours" binding:"omitempty,min=1,max=168"`
}

// AuthResponse 认证响应，返回 token 与基础用户信息。
type AuthResponse struct {
	Token  string `json:"token"`
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

// UserProfile 用户资料，用于前端展示。
type UserProfile struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// UpdateProfileRequest 更新个人资料请求。
type UpdateProfileRequest struct {
	Name string `json:"name" binding:"required,max=100"`
}
