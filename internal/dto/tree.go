package dto

// ---- 技能树 ----

// CreateTreeRequest 创建技能树请求。
type CreateTreeRequest struct {
	Name        string `json:"name" binding:"required,max=100"`
	Description string `json:"description" binding:"max=2000"`
	Domain      string `json:"domain" binding:"max=50"`
	IsPublic    bool   `json:"is_public"`
}

// UpdateTreeRequest 更新技能树请求。
type UpdateTreeRequest struct {
	Name        *string `json:"name" binding:"omitempty,max=100"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
	Domain      *string `json:"domain" binding:"omitempty,max=50"`
	IsPublic    *bool   `json:"is_public"`
}

// TreeResponse 技能树列表项响应。
type TreeResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Domain      string `json:"domain"`
	IsPublic    bool   `json:"is_public"`
	CreatedAt   string `json:"created_at"`
	NodeCount   int    `json:"node_count"` // 节点总数，列表展示用
}

// ---- 技能节点 ----

// CreateNodeRequest 创建节点请求。
type CreateNodeRequest struct {
	ParentID       *string `json:"parent_id"`
	Name           string  `json:"name" binding:"required,max=100"`
	Description    string  `json:"description" binding:"max=2000"`
	Status         string  `json:"status" binding:"omitempty,max=20"`
	EstimatedHours int     `json:"estimated_hours" binding:"min=0"`
	ResourceURL    string  `json:"resource_url" binding:"omitempty,url"`
}

// UpdateNodeRequest 更新节点请求（字段都可选）。
type UpdateNodeRequest struct {
	Name           *string `json:"name" binding:"omitempty,max=100"`
	Description    *string `json:"description" binding:"omitempty,max=2000"`
	EstimatedHours *int    `json:"estimated_hours" binding:"omitempty,min=0"`
	ResourceURL    *string `json:"resource_url" binding:"omitempty,url"`
}

// UpdateStatusRequest 更新节点学习状态请求。
type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,max=20"`
}

// UpdateSortRequest 拖拽排序请求，batch 用于一次更新多个节点顺序。
type UpdateSortRequest struct {
	Items      []SortItem `json:"items" binding:"required,min=1"`
	KeepParent bool       `json:"keep_parent"`
}

// SortItem 单个排序项。
type SortItem struct {
	ID        string  `json:"id" binding:"required"`
	ParentID  *string `json:"parent_id"` // 支持跨层级拖拽时更新父节点
	SortOrder int     `json:"sort_order"`
}

// NodeResponse 节点响应，含子节点构成树。
type NodeResponse struct {
	ID             string         `json:"id"`
	ParentID       *string        `json:"parent_id"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	Status         string         `json:"status"`
	EstimatedHours int            `json:"estimated_hours"`
	ResourceURL    string         `json:"resource_url"`
	SortOrder      int            `json:"sort_order"`
	UpdatedAt      string         `json:"updated_at"`
	Children       []NodeResponse `json:"children"`
	// 节点维度（叶子节点自身或子树聚合），用于雷达图/进度统计。
	SpentHours float64 `json:"spent_hours"`
}
