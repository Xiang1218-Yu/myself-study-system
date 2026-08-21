package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/middleware"
	"github.com/tog/skill-tracker/internal/service"
	"github.com/tog/skill-tracker/internal/utils"
)

// TreeHandler 技能树与节点 HTTP 适配。
type TreeHandler struct {
	svc *service.TreeService
}

func NewTreeHandler(svc *service.TreeService) *TreeHandler {
	return &TreeHandler{svc: svc}
}

// CreateTree POST /api/v1/trees
func (h *TreeHandler) CreateTree(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.CreateTreeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	tree, err := h.svc.CreateTree(uid, req)
	if err != nil {
		utils.FailInternal(c, "创建失败")
		return
	}
	utils.OK(c, tree)
}

// ListTrees GET /api/v1/trees
func (h *TreeHandler) ListTrees(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	trees, err := h.svc.ListTrees(uid)
	if err != nil {
		utils.FailInternal(c, "查询失败")
		return
	}
	utils.OK(c, trees)
}

// GetTree GET /api/v1/trees/:id
func (h *TreeHandler) GetTree(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	depth := 1
	tree, nodes, err := h.svc.GetTree(c.Param("id"), uid, depth)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, gin.H{"tree": tree, "nodes": nodes})
}

// UpdateTree PUT /api/v1/trees/:id
func (h *TreeHandler) UpdateTree(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.UpdateTreeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	if err := h.svc.UpdateTree(c.Param("id"), uid, req); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OKMsg(c, "更新成功")
}

// DeleteTree DELETE /api/v1/trees/:id
func (h *TreeHandler) DeleteTree(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	if err := h.svc.DeleteTree(c.Param("id"), uid); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OKMsg(c, "删除成功")
}

// CreateNode POST /api/v1/trees/:treeId/nodes
func (h *TreeHandler) CreateNode(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.CreateNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	node, err := h.svc.CreateNode(c.Param("treeId"), uid, req)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, node)
}

// UpdateNode PUT /api/v1/nodes/:id
func (h *TreeHandler) UpdateNode(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.UpdateNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	if err := h.svc.UpdateNode(c.Param("id"), uid, req); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OKMsg(c, "更新成功")
}

// DeleteNode DELETE /api/v1/nodes/:id
func (h *TreeHandler) DeleteNode(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	if err := h.svc.DeleteNode(c.Param("id"), uid); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OKMsg(c, "删除成功")
}

// UpdateNodeStatus PUT /api/v1/nodes/:id/status
func (h *TreeHandler) UpdateNodeStatus(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	if err := h.svc.UpdateStatus(c.Param("id"), uid, req.Status); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OKMsg(c, "状态已更新")
}

// UpdateNodeSort PUT /api/v1/nodes/:id/sort （文档路径含 :id，实际为批量更新）
func (h *TreeHandler) UpdateNodeSort(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	var req dto.UpdateSortRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailBadRequest(c, "请求参数非法: "+err.Error())
		return
	}
	if err := h.svc.UpdateSort(req.Items, uid); err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OKMsg(c, "排序已更新")
}

// GetNode GET /api/v1/nodes/:id （节点详情含日志，供节点详情页）
func (h *TreeHandler) GetNode(c *gin.Context) {
	uid := c.GetString(middleware.ContextUserID)
	node, logs, err := h.svc.GetNodeWithLogs(c.Param("id"), uid)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	utils.OK(c, gin.H{"node": node, "logs": logs})
}
