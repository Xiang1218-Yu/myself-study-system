package models

// LearningLog 学习日志表，对应文档 5.4。
type LearningLog struct {
	Base
	NodeID       string  `gorm:"type:varchar(36);index;not null" json:"node_id"`
	UserID       string  `gorm:"type:varchar(36);index;not null" json:"user_id"`
	Hours        float64 `gorm:"type:decimal(5,2);default:0" json:"hours"`
	Content      string  `gorm:"type:text" json:"content"`
	SourceTreeID string  `gorm:"type:varchar(36);index" json:"source_tree_id"`
}

func (LearningLog) TableName() string { return "learning_logs" }
