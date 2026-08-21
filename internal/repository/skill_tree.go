package repository

import (
	"errors"

	"github.com/tog/skill-tracker/internal/models"
	"gorm.io/gorm"
)

// SkillTreeRepository 技能树数据访问，单一职责：技能树表的读写。
// 节点的 CRUD 在 NodeRepository，这里只管树本身。
type SkillTreeRepository struct {
	db *gorm.DB
}

func NewSkillTreeRepository(db *gorm.DB) *SkillTreeRepository {
	return &SkillTreeRepository{db: db}
}

// Create 创建技能树。
func (r *SkillTreeRepository) Create(tree *models.SkillTree) error {
	return r.db.Create(tree).Error
}

// FindByID 查询单棵技能树（不含节点）。
func (r *SkillTreeRepository) FindByID(id string) (*models.SkillTree, error) {
	var t models.SkillTree
	if err := r.db.Unscoped().First(&t, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

// FindByIDForUser 查询并校验归属用户，避免越权访问。
func (r *SkillTreeRepository) FindByIDForUser(id, userID string) (*models.SkillTree, error) {
	var t models.SkillTree
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

// ListByUser 查询用户所有技能树，按创建时间倒序。
func (r *SkillTreeRepository) ListByUser(userID string) ([]models.SkillTree, error) {
	var trees []models.SkillTree
	if err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&trees).Error; err != nil {
		return nil, err
	}
	return trees, nil
}

// Update 更新技能树指定字段（map 形式，仅更新非 nil 字段）。
func (r *SkillTreeRepository) Update(id, userID string, fields map[string]interface{}) error {
	res := r.db.Model(&models.SkillTree{}).Where("id = ? AND user_id = ?", id, userID).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete 删除技能树。节点通过外键/级联在 NodeRepository 处理，这里仅删树记录。
func (r *SkillTreeRepository) Delete(id, userID string) error {
	res := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.SkillTree{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// CountNodes 统计某棵树下的节点总数，列表展示用。
func (r *SkillTreeRepository) CountNodes(treeID string) (int64, error) {
	var count int64
	err := r.db.Model(&models.SkillNode{}).Where("tree_id = ?", treeID).Count(&count).Error
	return count, err
}

// NodeIDsByTree 查询某棵树下所有节点 ID，删除树时级联删节点/日志用。
func (r *SkillTreeRepository) NodeIDsByTree(treeID string) ([]string, error) {
	var ids []string
	err := r.db.Model(&models.SkillNode{}).Where("tree_id = ?", treeID).Pluck("id", &ids).Error
	return ids, err
}
