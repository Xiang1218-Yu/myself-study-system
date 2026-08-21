// Package handler HTTP 适配层。每个文件对应一个领域，单一职责：解析请求、调用 service、返回响应。
// 不含业务规则，不做数据访问。
package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/middleware"
	"github.com/tog/skill-tracker/internal/service"
	"github.com/tog/skill-tracker/internal/utils"
)

// AuthHandler 认证 HTTP 适配。
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// Register POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	resp, err := h.svc.Register(req)
	if err != nil {
		h.writeAuthError(c, err)
		return
	}
	utils.OK(c, resp)
}

// Login POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	if req.SessionHours < 0 {
		utils.FailBadRequest(c, "会话时长不能为负数")
		return
	}
	resp, err := h.svc.Login(req)
	if err != nil {
		h.writeAuthError(c, err)
		return
	}
	utils.OK(c, resp)
}

// Profile GET /api/v1/auth/me
func (h *AuthHandler) Profile(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	resp, err := h.svc.Profile(uid)
	if err != nil {
		utils.FailInternal(c, "获取资料失败")
		return
	}
	utils.OK(c, resp)
}

// UpdateProfile PUT /api/v1/auth/me
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	if err := h.svc.UpdateProfile(uid, req); err != nil {
		utils.FailInternal(c, "更新资料失败")
		return
	}
	utils.OKMsg(c, "更新成功")
}

// writeAuthError 认证错误 → HTTP 状态映射，集中一处。
func (h *AuthHandler) writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrEmailExists):
		utils.Fail(c, http.StatusConflict, utils.CodeConflict, err.Error())
	case errors.Is(err, service.ErrInvalidCredential):
		utils.FailUnauthorized(c, err.Error())
	default:
		utils.FailInternal(c, "服务异常")
	}
}
