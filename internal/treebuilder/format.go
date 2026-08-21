package treebuilder

import "time"

// formatTime 统一时间格式，供 DTO 序列化。集中一处便于调整。
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	// 使用与 JavaScript Date 兼容的 RFC3339，前端 new Date() 可直接解析。
	return t.UTC().Format(time.RFC3339)
}
