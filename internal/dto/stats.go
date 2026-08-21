package dto

// ---- 统计与可视化 ----

// StatsResponse 进度统计，对应 GET /trees/:id/stats。
type StatsResponse struct {
	TreeID     string         `json:"tree_id"`
	TotalNodes int            `json:"total_nodes"`
	StatusDist map[string]int `json:"status_distribution"` // 各状态节点数
	Mastered   int            `json:"mastered"`            // 已掌握+已精通
	Percentage int            `json:"percentage"`          // 进度百分比
	TotalHours float64        `json:"total_hours"`         // 累计学习时长
	DaysActive int            `json:"days_active"`         // 有学习记录的天数
	// 时间线：按天聚合的学习时长
	Timeline   []TimelinePoint `json:"timeline"`
	WindowDays int             `json:"window_days"`
}

// TimelinePoint 时间线单点。
type TimelinePoint struct {
	Date  string  `json:"date"` // YYYY-MM-DD
	Hours float64 `json:"hours"`
}

// RadarResponse 雷达图数据，对应 GET /trees/:id/radar。
// 以「二级节点（根的直接子节点）」为维度，计算其子树平均掌握度。
type RadarResponse struct {
	TreeID string    `json:"tree_id"`
	Labels []string  `json:"labels"`
	Values []float64 `json:"values"` // 0-100，掌握度
}
