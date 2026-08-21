package repository

import (
	"errors"

	"github.com/tog/skill-tracker/internal/models"
	"gorm.io/gorm"
)

// NodeRepository 技能节点数据访问，单一职责：节点表的读写与子树操作。
// 注意：节点的「归属校验」需先确认节点所在树属于该用户，业务层组合实现，
// repository 只提供按 ID/TreeID 的查询。
type NodeRepository struct {
	db *gorm.DB
}

func NewNodeRepository(db *gorm.DB) *NodeRepository {
	return &NodeRepository{db: db}
}

// Create 创建节点。
func (r *NodeRepository) Create(node *models.SkillNode) error {
	return r.db.Create(node).Error
}

// FindByID 按 ID 查询节点。
func (r *NodeRepository) FindByID(id string) (*models.SkillNode, error) {
	var n models.SkillNode
	if err := r.db.First(&n, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &n, nil
}

// ListByTree 查询某棵树下所有节点，按 sort_order 排序。
// 不在 DB 层构建树（DB 只返回扁平列表），建树交给 service 层。
func (r *NodeRepository) ListByTree(treeID string) ([]models.SkillNode, error) {
	var nodes []models.SkillNode
	err := r.db.Where("tree_id = ?", treeID).Order("sort_order ASC, created_at ASC").Find(&nodes).Error
	return nodes, err
}

// Update 更新节点指定字段。
func (r *NodeRepository) Update(id string, fields map[string]interface{}) error {
	res := r.db.Model(&models.SkillNode{}).Where("id = ?", id).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateStatus 仅更新状态。
func (r *NodeRepository) UpdateStatus(id, status string) error {
	return r.Update(id, map[string]interface{}{"status": status})
}

// BatchUpdateSort 批量更新排序与父节点，单事务保证原子性。
// 用于拖拽排序：一次请求可能改动多个节点的 order/parent。
func (r *NodeRepository) BatchUpdateSort(items []NodeSortItem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, it := range items {
			fields := map[string]interface{}{"sort_order": it.SortOrder}
			if !it.KeepParent {
				if it.ParentID != nil {
					fields["parent_id"] = *it.ParentID
				} else {
					fields["parent_id"] = nil
				}
			}
			if err := tx.Model(&models.SkillNode{}).Where("id = ?", it.ID).Updates(fields).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// NodeSortItem 排序更新项，与 dto 解耦（repository 不依赖 dto）。
type NodeSortItem struct {
	ID         string
	ParentID   *string
	SortOrder  int
	KeepParent bool
}

// DeleteSubtree 删除节点及其整棵子树。
// 采用「先收集所有后代 ID 再批量删除」避免递归事务嵌套。
func (r *NodeRepository) DeleteSubtree(nodeID string) error {
	all := map[string]bool{nodeID: true}
	frontier := []string{nodeID}
	// 迭代收集后代，直到没有新增
	for len(frontier) > 0 {
		var children []string
		err := r.db.Model(&models.SkillNode{}).
			Where("parent_id IN ?", frontier).Pluck("id", &children).Error
		if err != nil {
			return err
		}
		frontier = frontier[:0]
		for _, c := range children {
			if !all[c] {
				all[c] = true
				frontier = append(frontier, c)
			}
		}
	}
	ids := make([]string, 0, len(all))
	for id := range all {
		ids = append(ids, id)
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 先删日志再删节点，保持引用一致（外键约束已关闭，仍按顺序清理）。
		if err := tx.Where("node_id IN ?", ids).Delete(&models.LearningLog{}).Error; err != nil {
			return err
		}
		if err := tx.Where("node_id IN ?", ids).Delete(&models.GoalNode{}).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", ids).Delete(&models.SkillNode{}).Error
	})
}

// DeleteByTree 删除某棵树下所有节点（删树时级联）。返回被删节点 ID 供清理日志。
func (r *NodeRepository) DeleteByTree(treeID string) ([]string, error) {
	ids, err := r.NodeIDsByTree(treeID)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return ids, nil
	}
	err = r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("node_id IN ?", ids).Delete(&models.LearningLog{}).Error; err != nil {
			return err
		}
		if err := tx.Where("node_id IN ?", ids).Delete(&models.GoalNode{}).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", ids).Delete(&models.SkillNode{}).Error
	})
	return ids, err
}

// NodeIDsByTree 复用 tree repo 的逻辑，避免循环依赖，此处独立实现。
func (r *NodeRepository) NodeIDsByTree(treeID string) ([]string, error) {
	var ids []string
	err := r.db.Model(&models.SkillNode{}).Where("tree_id = ?", treeID).Pluck("id", &ids).Error
	return ids, err
}
