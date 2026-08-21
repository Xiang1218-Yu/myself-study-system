// Package treebuilder 负责把扁平节点列表组装成树。单一职责：纯数据结构转换，无 IO。
// 抽出独立包，使 service/handler/导出模块都可复用。
package treebuilder

import (
	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/models"
)

// Build 将扁平节点列表组装为多叉树，根节点（parent_id 为空）作为顶层。
// hoursByNode 为可选的「节点累计学习时长」，传入则填充 SpentHours 字段。
func Build(nodes []models.SkillNode, hoursByNode map[string]float64) []dto.NodeResponse {
	byParent := make(map[string][]*dto.NodeResponse)
	resp := make([]*dto.NodeResponse, 0, len(nodes))
	hours := hoursByNode
	if hours == nil {
		hours = map[string]float64{}
	}

	// 第一遍：模型转 DTO 并按 parent 分桶
	for i := range nodes {
		n := &nodes[i]
		node := toResponse(n, hours[n.ID])
		resp = append(resp, node)
		parentKey := ""
		if n.ParentID != nil {
			parentKey = *n.ParentID
		}
		byParent[parentKey] = append(byParent[parentKey], node)
	}

	// 第二遍：挂载子节点
	for _, node := range resp {
		node.Children = toChildren(byParent[node.ID])
	}

	// 返回根
	roots := byParent[""]
	out := make([]dto.NodeResponse, 0, len(roots))
	for _, r := range roots {
		out = append(out, *r)
	}
	return out
}

// BuildWithDepth 按入口指定的最大层级组装树。
func BuildWithDepth(nodes []models.SkillNode, hoursByNode map[string]float64, depth int) []dto.NodeResponse {
	result := Build(nodes, hoursByNode)
	if depth <= 1 {
		for i := range result {
			for j := range result[i].Children {
				result[i].Children[j].Children = nil
			}
		}
	}
	return result
}

// toChildren 把 []*NodeResponse 转 []NodeResponse（拷贝值，避免共享指针）。
func toChildren(in []*dto.NodeResponse) []dto.NodeResponse {
	if len(in) == 0 {
		return nil
	}
	out := make([]dto.NodeResponse, 0, len(in))
	for _, c := range in {
		out = append(out, *c)
	}
	return out
}

// toResponse 单个模型转 DTO。
func toResponse(n *models.SkillNode, spent float64) *dto.NodeResponse {
	return &dto.NodeResponse{
		ID:             n.ID,
		ParentID:       n.ParentID,
		Name:           n.Name,
		Description:    n.Description,
		Status:         n.Status,
		EstimatedHours: n.EstimatedHours,
		ResourceURL:    n.ResourceURL,
		SortOrder:      n.SortOrder,
		UpdatedAt:      formatTime(n.UpdatedAt),
		SpentHours:     spent,
	}
}
