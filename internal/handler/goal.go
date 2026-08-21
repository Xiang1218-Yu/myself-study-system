package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/middleware"
	"github.com/tog/skill-tracker/internal/service"
	"github.com/tog/skill-tracker/internal/utils"
)

// GoalHandler 学习目标 HTTP 适配。
type GoalHandler struct {
	svc *service.GoalService
}

func NewGoalHandler(svc *service.GoalService) *GoalHandler {
	return &GoalHandler{svc: svc}
}

// CreateGoal POST /api/v1/goals
func (h *GoalHandler) CreateGoal(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.CreateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	resp, err := h.svc.CreateGoal(uid, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, resp)
}

// ListGoals GET /api/v1/goals
func (h *GoalHandler) ListGoals(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	goals, err := h.svc.ListGoals(uid)
	if err != nil {
		utils.FailInternal(c, "查询失败")
		return
	}
	utils.OK(c, goals)
}

// UpdateGoal PUT /api/v1/goals/:id
func (h *GoalHandler) UpdateGoal(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.UpdateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	replaceNodes := req.ReplaceNodes == nil || *req.ReplaceNodes
	if err := h.svc.UpdateGoalWithReplace(c.Param("id"), uid, req, replaceNodes); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OKMsg(c, "更新成功")
}

// DeleteGoal DELETE /api/v1/goals/:id
func (h *GoalHandler) DeleteGoal(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	if err := h.svc.DeleteGoal(c.Param("id"), uid); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OKMsg(c, "删除成功")
}
