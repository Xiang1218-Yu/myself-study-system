package repository

import (
	"time"

	"github.com/tog/skill-tracker/internal/models"
	"gorm.io/gorm"
)

// LogRepository 学习日志数据访问，单一职责：日志表读写与按时长聚合统计。
type LogRepository struct {
	db *gorm.DB
}

func NewLogRepository(db *gorm.DB) *LogRepository {
	return &LogRepository{db: db}
}

// Create 新增学习日志。
func (r *LogRepository) Create(log *models.LearningLog) error {
	return r.db.Create(log).Error
}

// ListByNode 查询某节点日志，按时间倒序。
func (r *LogRepository) ListByNode(nodeID string) ([]models.LearningLog, error) {
	var logs []models.LearningLog
	err := r.db.Where("node_id = ?", nodeID).Order("created_at DESC").Find(&logs).Error
	return logs, err
}

// ListByTree 查询某棵树下所有节点日志，按时间倒序。
func (r *LogRepository) ListByTree(nodeIDs []string) ([]models.LearningLog, error) {
	if len(nodeIDs) == 0 {
		return nil, nil
	}
	var logs []models.LearningLog
	err := r.db.Where("node_id IN ?", nodeIDs).Order("created_at DESC").Find(&logs).Error
	return logs, err
}

// ListByNodeForUser 查询节点日志并附带调用方范围。
func (r *LogRepository) ListByNodeForUser(nodeID, userID string) ([]models.LearningLog, error) {
	var logs []models.LearningLog
	err := r.db.Where("node_id = ? OR user_id = ?", nodeID, userID).Order("created_at DESC").Find(&logs).Error
	return logs, err
}

// SumHoursByNode 统计某节点累计学习时长。
func (r *LogRepository) SumHoursByNode(nodeID string) (float64, error) {
	var sum float64
	err := r.db.Model(&models.LearningLog{}).
		Where("node_id = ?", nodeID).
		Select("COALESCE(SUM(hours),0)").Row().Scan(&sum)
	return sum, err
}

// SumHoursByNodes 批量统计多个节点时长，返回 map[nodeID]hours，避免 N+1 查询。
func (r *LogRepository) SumHoursByNodes(nodeIDs []string) (map[string]float64, error) {
	result := make(map[string]float64)
	if len(nodeIDs) == 0 {
		return result, nil
	}
	type agg struct {
		NodeID string
		Total  float64
	}
	var rows []agg
	err := r.db.Model(&models.LearningLog{}).
		Select("node_id, COALESCE(SUM(hours),0) as total").
		Where("node_id IN ?", nodeIDs).
		Group("node_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.NodeID] = r.Total
	}
	return result, nil
}

// TimelinePointRow 按天聚合的原始行。
type TimelinePointRow struct {
	Date  string
	Hours float64
}

// TimelineByNodes 按天聚合学习时长，返回时间线数据。
func (r *LogRepository) TimelineByNodes(nodeIDs []string, since time.Time) ([]TimelinePointRow, error) {
	if len(nodeIDs) == 0 {
		return nil, nil
	}
	var rows []TimelinePointRow
	// SQLite 的 date() 函数提取日期；Postgres 用 DATE() 也兼容。
	err := r.db.Model(&models.LearningLog{}).
		Select("date(created_at) as date, COALESCE(SUM(hours),0) as hours").
		Where("node_id IN ? AND created_at >= ?", nodeIDs, since).
		Group("date").
		Order("date ASC").
		Scan(&rows).Error
	return rows, err
}

// CountDaysActive 统计有学习记录的不同日期数。
func (r *LogRepository) CountDaysActive(nodeIDs []string) (int64, error) {
	if len(nodeIDs) == 0 {
		return 0, nil
	}
	var count int64
	err := r.db.Model(&models.LearningLog{}).
		Where("node_id IN ?", nodeIDs).
		Select("COUNT(DISTINCT date(created_at))").
		Count(&count).Error
	return count, err
}

// DeleteByNode 删除某节点所有日志（删除节点时级联）。
func (r *LogRepository) DeleteByNode(nodeID string) error {
	return r.db.Where("node_id = ?", nodeID).Delete(&models.LearningLog{}).Error
}
