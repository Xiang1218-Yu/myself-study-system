package models

// SkillTree 技能树表，对应文档 5.2。
type SkillTree struct {
	Base
	UserID      string `gorm:"type:varchar(36);index;not null" json:"user_id"`
	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	Domain      string `gorm:"type:varchar(50)" json:"domain"`
	IsPublic    bool   `gorm:"default:false" json:"is_public"`
	ViewerID    string `gorm:"-" json:"viewer_id,omitempty"`
}

// OwnedBy reports whether this tree belongs to the supplied user.
func (t SkillTree) OwnedBy(userID string) bool {
	return t.UserID == userID
}

func (SkillTree) TableName() string { return "skill_trees" }

// SkillNode 技能节点表，对应文档 5.3。
type SkillNode struct {
	Base
	TreeID         string  `gorm:"type:varchar(36);index;not null" json:"tree_id"`
	ParentID       *string `gorm:"type:varchar(36);index" json:"parent_id"` // nil 为根节点
	Name           string  `gorm:"type:varchar(100);not null" json:"name"`
	Description    string  `gorm:"type:text" json:"description"`
	Status         string  `gorm:"type:varchar(20);default:'not_started';index" json:"status"`
	EstimatedHours int     `gorm:"default:0" json:"estimated_hours"`
	ResourceURL    string  `gorm:"type:varchar(500)" json:"resource_url"`
	SortOrder      int     `gorm:"default:0" json:"sort_order"`
}

func (SkillNode) TableName() string { return "skill_nodes" }

// 状态枚举常量，集中定义避免魔法字符串。
const (
	// 节点状态
	StatusNotStarted = "not_started"
	StatusLearning   = "learning"
	StatusMastered   = "mastered"
	StatusExpert     = "expert"

	// 目标状态
	GoalActive    = "active"
	GoalCompleted = "completed"
	GoalExpired   = "expired"
)

// NodeStatuses 返回全部合法节点状态，供校验与前端展示复用。
func NodeStatuses() []string {
	return []string{StatusNotStarted, StatusLearning, StatusMastered, StatusExpert}
}

// IsValidNodeStatus 判断状态是否合法。
func IsValidNodeStatus(s string) bool {
	for _, v := range NodeStatuses() {
		if v == s {
			return true
		}
	}
	return false
}
