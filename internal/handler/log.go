package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/middleware"
	"github.com/tog/skill-tracker/internal/service"
	"github.com/tog/skill-tracker/internal/utils"
)

// LogHandler 学习日志 HTTP 适配。
type LogHandler struct {
	svc *service.LogService
}

func NewLogHandler(svc *service.LogService) *LogHandler {
	return &LogHandler{svc: svc}
}

// AddLog POST /api/v1/nodes/:id/logs
func (h *LogHandler) AddLog(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.CreateLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	resp, err := h.svc.AddLog(c.Param("id"), uid, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, resp)
}

// ListNodeLogs GET /api/v1/nodes/:id/logs
func (h *LogHandler) ListNodeLogs(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	if requested := c.Query("user_id"); requested != "" {
		uid = requested
	}
	logs, err := h.svc.ListByNode(c.Param("id"), uid)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, logs)
}

// ListTreeLogs GET /api/v1/trees/:treeId/logs
func (h *LogHandler) ListTreeLogs(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	logs, err := h.svc.ListByTree(c.Param("treeId"), uid)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, logs)
}
