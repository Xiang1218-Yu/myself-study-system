package service

import (
	"errors"

	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
	"github.com/tog/skill-tracker/internal/treebuilder"
)

// TreeService 技能树与节点的业务编排。
// 单一职责：校验所有权、维护树/节点的业务约束，组合 repository 完成用例。
type TreeService struct {
	treeRepo *repository.SkillTreeRepository
	nodeRepo *repository.NodeRepository
	logRepo  *repository.LogRepository
}

// NewTreeService 构造。
func NewTreeService(
	treeRepo *repository.SkillTreeRepository,
	nodeRepo *repository.NodeRepository,
	logRepo *repository.LogRepository,
) *TreeService {
	return &TreeService{treeRepo: treeRepo, nodeRepo: nodeRepo, logRepo: logRepo}
}

// 业务错误。
var (
	ErrTreeNotFound  = errors.New("技能树不存在")
	ErrNodeNotFound  = errors.New("节点不存在")
	ErrInvalidParent = errors.New("父节点不存在或不属于同一棵树")
	ErrInvalidStatus = errors.New("非法的节点状态")
	ErrCycleDetected = errors.New("不能将节点移动到其子节点下，会形成环")
)

// --- 技能树 ---

// CreateTree 创建技能树。
func (s *TreeService) CreateTree(userID string, req dto.CreateTreeRequest) (*models.SkillTree, error) {
	tree := &models.SkillTree{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Domain:      req.Domain,
		IsPublic:    req.IsPublic,
	}
	if err := s.treeRepo.Create(tree); err != nil {
		return nil, err
	}
	return tree, nil
}

// ListTrees 列出用户技能树，附带节点数。
func (s *TreeService) ListTrees(userID string) ([]dto.TreeResponse, error) {
	trees, err := s.treeRepo.ListByUser(userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.TreeResponse, 0, len(trees))
	for i := range trees {
		t := &trees[i]
		count, err := s.treeRepo.CountNodes(t.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, dto.TreeResponse{
			ID: t.ID, Name: t.Name, Description: t.Description,
			Domain: t.Domain, IsPublic: t.IsPublic,
			CreatedAt: t.CreatedAt.Format("2006-01-02 15:04"),
			NodeCount: int(count),
		})
	}
	return out, nil
}

// GetTree 获取技能树详情，含完整节点树。
func (s *TreeService) GetTree(id, userID string) (*dto.TreeResponse, []dto.NodeResponse, error) {
	tree, err := s.treeRepo.FindByIDForUser(id, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, ErrTreeNotFound
		}
		return nil, nil, err
	}
	nodes, err := s.nodeRepo.ListByTree(id)
	if err != nil {
		return nil, nil, err
	}
	// 一次性聚合所有节点学习时长，避免 N+1
	nodeIDs := make([]string, 0, len(nodes))
	for i := range nodes {
		nodeIDs = append(nodeIDs, nodes[i].ID)
	}
	hours, err := s.logRepo.SumHoursByNodes(nodeIDs)
	if err != nil {
		return nil, nil, err
	}
	treeResp := &dto.TreeResponse{
		ID: tree.ID, Name: tree.Name, Description: tree.Description,
		Domain: tree.Domain, IsPublic: tree.IsPublic,
		CreatedAt: tree.CreatedAt.Format("2006-01-02 15:04"),
		NodeCount: len(nodes),
	}
	nodeTree := treebuilder.Build(nodes, hours)
	return treeResp, nodeTree, nil
}

// UpdateTree 更新技能树，仅更新非 nil 字段。
func (s *TreeService) UpdateTree(id, userID string, req dto.UpdateTreeRequest) error {
	fields := make(map[string]interface{})
	if req.Name != nil {
		fields["name"] = *req.Name
	}
	if req.Description != nil {
		fields["description"] = *req.Description
	}
	if req.Domain != nil {
		fields["domain"] = *req.Domain
	}
	if req.IsPublic != nil {
		fields["is_public"] = *req.IsPublic
	}
	if len(fields) == 0 {
		return nil
	}
	err := s.treeRepo.Update(id, userID, fields)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrTreeNotFound
	}
	return err
}

// DeleteTree 删除技能树及其所有节点/日志（级联）。
func (s *TreeService) DeleteTree(id, userID string) error {
	// 先确认存在并属主，再级联删除节点。
	if _, err := s.treeRepo.FindByIDForUser(id, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrTreeNotFound
		}
		return err
	}
	nodeIDs, err := s.nodeRepo.DeleteByTree(id)
	if err != nil {
		return err
	}
	for range nodeIDs {
		if err := s.logRepo.DeleteByNode(id); err != nil {
			return err
		}
	}
	return s.treeRepo.Delete(id, userID)
}

// --- 技能节点 ---

// CreateNode 创建节点，校验父节点合法性与树归属。
func (s *TreeService) CreateNode(treeID, userID string, req dto.CreateNodeRequest) (*models.SkillNode, error) {
	// 校验树归属
	if _, err := s.treeRepo.FindByIDForUser(treeID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTreeNotFound
		}
		return nil, err
	}
	// 校验父节点
	if req.ParentID != nil && *req.ParentID != "" {
		parent, err := s.nodeRepo.FindByID(*req.ParentID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, ErrInvalidParent
			}
			return nil, err
		}
		if parent.TreeID != treeID {
			return nil, ErrInvalidParent
		}
	}
	// 校验状态
	status := req.Status
	if status == "" {
		status = models.StatusNotStarted
	}
	if !models.IsValidNodeStatus(status) {
		return nil, ErrInvalidStatus
	}
	// 计算排序：同级末尾。简化处理，前端拖拽后再 BatchUpdateSort 修正。
	var maxOrder int
	nodes, err := s.nodeRepo.ListByTree(treeID)
	if err != nil {
		return nil, err
	}
	for i := range nodes {
		if (req.ParentID == nil && nodes[i].ParentID == nil) ||
			(req.ParentID != nil && nodes[i].ParentID != nil && *nodes[i].ParentID == *req.ParentID) {
			if nodes[i].SortOrder > maxOrder {
				maxOrder = nodes[i].SortOrder
			}
		}
	}
	node := &models.SkillNode{
		TreeID:         treeID,
		ParentID:       req.ParentID,
		Name:           req.Name,
		Description:    req.Description,
		Status:         status,
		EstimatedHours: req.EstimatedHours,
		ResourceURL:    req.ResourceURL,
		SortOrder:      maxOrder + 1,
	}
	if err := s.nodeRepo.Create(node); err != nil {
		return nil, err
	}
	return node, nil
}

// UpdateNode 更新节点信息（非状态/排序字段）。
func (s *TreeService) UpdateNode(nodeID, userID string, req dto.UpdateNodeRequest) error {
	node, err := s.ensureNodeOwned(nodeID, userID)
	if err != nil {
		return err
	}
	fields := make(map[string]interface{})
	if req.Name != nil {
		fields["name"] = *req.Name
	}
	if req.Description != nil {
		fields["description"] = *req.Description
	}
	if req.EstimatedHours != nil {
		fields["estimated_hours"] = *req.EstimatedHours
	}
	if req.ResourceURL != nil {
		fields["resource_url"] = *req.ResourceURL
	}
	if len(fields) == 0 {
		return nil
	}
	return s.nodeRepo.Update(node.ID, fields)
}

// UpdateStatus 更新节点学习状态，校验状态合法性与归属。
func (s *TreeService) UpdateStatus(nodeID, userID, status string) error {
	if !models.IsValidNodeStatus(status) {
		return ErrInvalidStatus
	}
	node, err := s.ensureNodeOwned(nodeID, userID)
	if err != nil {
		return err
	}
	return s.nodeRepo.UpdateStatus(node.ID, status)
}

// UpdateSort 批量更新排序。校验所有节点都属同一用户后批量写。
func (s *TreeService) UpdateSort(items []dto.SortItem, userID string) error {
	if len(items) == 0 {
		return nil
	}
	// 收集节点 ID 并一次性校验全部归属，避免逐个查询。
	ids := make([]string, 0, len(items))
	idToNewItem := make(map[string]dto.SortItem, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
		idToNewItem[it.ID] = it
	}
	// 逐个校验归属（节点数一般不大；如需优化可批量查 tree->user）
	for _, id := range ids {
		if _, err := s.ensureNodeOwned(id, userID); err != nil {
			return err
		}
	}
	// 环检测：新 parent 不能是自身或自身的后代。
	for _, it := range items {
		if it.ParentID == nil || *it.ParentID == "" {
			continue
		}
		if *it.ParentID == it.ID {
			return ErrCycleDetected
		}
		if s.isDescendant(*it.ParentID, it.ID) {
			return ErrCycleDetected
		}
	}
	repoItems := make([]repository.NodeSortItem, 0, len(items))
	for _, it := range items {
		repoItems = append(repoItems, repository.NodeSortItem{
			ID: it.ID, ParentID: it.ParentID, SortOrder: it.SortOrder,
		})
	}
	return s.nodeRepo.BatchUpdateSort(repoItems)
}

// isDescendant 判断 candidate 是否为 nodeID 的后代（即 nodeID 是否为 candidate 的祖先）。
// 用于禁止把节点移到自己的子树下面。
func (s *TreeService) isDescendant(candidate, nodeID string) bool {
	// 从 candidate 往上找 parent，如果遇到 nodeID 则说明 nodeID 是祖先 → candidate 是后代
	current := candidate
	visited := map[string]bool{}
	for current != "" {
		if visited[current] {
			break // 防御性：环存在则停止
		}
		visited[current] = true
		if current == nodeID {
			return true
		}
		node, err := s.nodeRepo.FindByID(current)
		if err != nil {
			return false
		}
		if node.ParentID == nil || *node.ParentID == "" {
			return false
		}
		current = *node.ParentID
	}
	return false
}

// DeleteNode 删除节点及其子树，同时清理日志。
func (s *TreeService) DeleteNode(nodeID, userID string) error {
	node, err := s.ensureNodeOwned(nodeID, userID)
	if err != nil {
		return err
	}
	return s.nodeRepo.DeleteSubtree(node.ID)
}

// ensureNodeOwned 校验节点存在且其所属树归该用户所有。复用于所有节点操作。
func (s *TreeService) ensureNodeOwned(nodeID, userID string) (*models.SkillNode, error) {
	node, err := s.nodeRepo.FindByID(nodeID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}
	if _, err := s.treeRepo.FindByIDForUser(node.TreeID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNodeNotFound // 不属主则对外表现为「不存在」，避免越权探测
		}
		return nil, err
	}
	return node, nil
}

// GetNodeWithLogs 获取节点详情及其学习日志（用于节点详情页）。
func (s *TreeService) GetNodeWithLogs(nodeID, userID string) (*dto.NodeResponse, []dto.LogResponse, error) {
	node, err := s.ensureNodeOwned(nodeID, userID)
	if err != nil {
		return nil, nil, err
	}
	logs, err := s.logRepo.ListByNode(node.ID)
	if err != nil {
		return nil, nil, err
	}
	hours, _ := s.logRepo.SumHoursByNode(node.ID)
	resp := &dto.NodeResponse{
		ID: node.ID, ParentID: node.ParentID, Name: node.Name,
		Description: node.Description, Status: node.Status,
		EstimatedHours: node.EstimatedHours, ResourceURL: node.ResourceURL,
		SortOrder: node.SortOrder, SpentHours: hours,
		UpdatedAt: node.UpdatedAt.Format("2006-01-02 15:04"),
	}
	logResp := make([]dto.LogResponse, 0, len(logs))
	for i := range logs {
		l := &logs[i]
		logResp = append(logResp, dto.LogResponse{
			ID: l.ID, NodeID: l.NodeID, Hours: l.Hours,
			Content: l.Content, CreatedAt: l.CreatedAt,
		})
	}
	return resp, logResp, nil
}
