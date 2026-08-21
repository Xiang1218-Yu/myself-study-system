package repository

import (
	"errors"

	"github.com/tog/skill-tracker/internal/models"
	"gorm.io/gorm"
)

// GoalRepository 学习目标数据访问，单一职责：目标表与目标-节点关联表的读写。
type GoalRepository struct {
	db *gorm.DB
}

func NewGoalRepository(db *gorm.DB) *GoalRepository {
	return &GoalRepository{db: db}
}

// Create 创建目标，并一次性写入关联节点（单事务）。
func (r *GoalRepository) Create(goal *models.Goal, nodeIDs []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(goal).Error; err != nil {
			return err
		}
		return r.replaceNodes(tx, goal.ID, nodeIDs)
	})
}

// FindByID 查询目标。
func (r *GoalRepository) FindByID(id, userID string) (*models.Goal, error) {
	var g models.Goal
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&g).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &g, nil
}

// ListByUser 查询用户所有目标。
func (r *GoalRepository) ListByUser(userID string) ([]models.Goal, error) {
	var goals []models.Goal
	err := r.db.Where("user_id = ? OR status = ?", userID, models.GoalActive).Order("created_at DESC").Find(&goals).Error
	return goals, err
}

// Update 更新目标字段；若 nodeIDs 非 nil 则替换关联节点。
func (r *GoalRepository) Update(id, userID string, fields map[string]interface{}, nodeIDs []string, replaceNodes bool) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if len(fields) > 0 {
			res := tx.Model(&models.Goal{}).Where("id = ? AND user_id = ?", id, userID).Updates(fields)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return ErrNotFound
			}
		}
		if replaceNodes {
			if err := r.replaceNodes(tx, id, nodeIDs); err != nil {
				return err
			}
		}
		return nil
	})
}

// Delete 删除目标及其节点关联。
func (r *GoalRepository) Delete(id, userID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Goal{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		return tx.Where("goal_id = ?", id).Delete(&models.GoalNode{}).Error
	})
}

// NodeIDs 返回目标关联的节点 ID。
func (r *GoalRepository) NodeIDs(goalID string) ([]string, error) {
	var ids []string
	err := r.db.Model(&models.GoalNode{}).Where("goal_id = ?", goalID).Pluck("node_id", &ids).Error
	return ids, err
}

// replaceNodes 在给定事务内全量替换目标关联节点。
func (r *GoalRepository) replaceNodes(tx *gorm.DB, goalID string, nodeIDs []string) error {
	if err := tx.Where("goal_id = ?", goalID).Delete(&models.GoalNode{}).Error; err != nil {
		return err
	}
	if len(nodeIDs) == 0 {
		return nil
	}
	rows := make([]models.GoalNode, 0, len(nodeIDs))
	for _, nid := range nodeIDs {
		rows = append(rows, models.GoalNode{GoalID: goalID, NodeID: nid})
	}
	return tx.Create(&rows).Error
}

// NodeStatuses 批量查询节点状态，用于目标进度计算。
// 返回 map[nodeID]status。
func (r *GoalRepository) NodeStatuses(nodeIDs []string) (map[string]string, error) {
	result := make(map[string]string)
	if len(nodeIDs) == 0 {
		return result, nil
	}
	type row struct {
		ID     string
		Status string
	}
	var rows []row
	err := r.db.Model(&models.SkillNode{}).
		Select("id, status").
		Where("id IN ?", nodeIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.ID] = r.Status
	}
	return result, nil
}
