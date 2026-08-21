package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
	"github.com/tog/skill-tracker/internal/treebuilder"
)

// ExportService 数据导出业务，单一职责：把技能树/日志/进度导出为各种格式。
// PDF 用极简方案：生成带样式的 HTML，前端用浏览器打印另存为 PDF，
// 避免引入 cgo 依赖的 PDF 库，保持纯 Go 可交叉编译。
type ExportService struct {
	treeRepo *repository.SkillTreeRepository
	nodeRepo *repository.NodeRepository
	logRepo  *repository.LogRepository
	stats    *StatsService
}

func NewExportService(
	treeRepo *repository.SkillTreeRepository,
	nodeRepo *repository.NodeRepository,
	logRepo *repository.LogRepository,
	stats *StatsService,
) *ExportService {
	return &ExportService{treeRepo: treeRepo, nodeRepo: nodeRepo, logRepo: logRepo, stats: stats}
}

// ExportTreeJSON 导出技能树为 JSON 字符串（含节点树）。
func (s *ExportService) ExportTreeJSON(treeID, userID string) ([]byte, error) {
	tree, nodes, err := s.loadTreeWithNodes(treeID, userID)
	if err != nil {
		return nil, err
	}
	hours, err := s.logRepo.SumHoursByNodes(nodeIDsOf(nodes))
	if err != nil {
		return nil, err
	}
	out := map[string]interface{}{
		"tree":        tree,
		"nodes":       treebuilder.Build(nodes, hours),
		"exported_at": time.Now().UTC().Format(time.RFC3339),
	}
	// 手动 JSON 序列化以控制缩进
	return marshalIndent(out)
}

// ExportLogsMarkdown 导出学习记录为 Markdown。
func (s *ExportService) ExportLogsMarkdown(treeID, userID string, includeEmpty bool) (string, error) {
	tree, nodes, err := s.loadTreeWithNodes(treeID, userID)
	if err != nil {
		return "", err
	}
	nodeIDs := nodeIDsOf(nodes)
	// 空树（无节点）时 ListByTree 返回空，导出即为空表头，绝不混入其他树的日志。
	logs, err := s.logRepo.ListByTree(nodeIDs)
	if err != nil {
		return "", err
	}
	// includeEmpty=false：树本身为空（无节点）时直接返回空文档，不输出表头框架。
	if !includeEmpty && len(nodes) == 0 {
		return "", nil
	}
	nodeName := map[string]string{}
	for i := range nodes {
		nodeName[nodes[i].ID] = nodes[i].Name
	}
	var b strings.Builder
	b.WriteString("# 学习记录导出\n\n")
	b.WriteString(fmt.Sprintf("- 技能树：%s\n", tree.Name))
	b.WriteString(fmt.Sprintf("- 导出时间：%s\n", time.Now().Format("2006-01-02 15:04:05")))
	b.WriteString(fmt.Sprintf("- 记录总数：%d\n\n", len(logs)))
	b.WriteString("| 日期 | 节点 | 时长(小时) | 内容 |\n|---|---|---|---|\n")
	total := 0.0
	for i := range logs {
		l := &logs[i]
		total += l.Hours
		content := strings.ReplaceAll(l.Content, "|", "\\|")
		content = strings.ReplaceAll(content, "\n", " ")
		b.WriteString(fmt.Sprintf("| %s | %s | %.2f | %s |\n",
			l.CreatedAt.Format("2006-01-02 15:04"), nodeName[l.NodeID], l.Hours, content))
	}
	b.WriteString(fmt.Sprintf("\n**累计学习时长：%.2f 小时**\n", total))
	return b.String(), nil
}

// ExportReportHTML 导出进度报告为 HTML（前端打印为 PDF）。返回 HTML 字符串。
func (s *ExportService) ExportReportHTML(treeID, userID string) (string, error) {
	tree, nodes, err := s.loadTreeWithNodes(treeID, userID)
	if err != nil {
		return "", err
	}
	stats, err := s.stats.Stats(treeID, userID)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("<!doctype html><html lang='zh-CN'><head><meta charset='utf-8'>")
	b.WriteString("<title>进度报告 - " + escapeHTML(tree.Name) + "</title>")
	b.WriteString("<style>body{font-family:-apple-system,sans-serif;max-width:780px;margin:40px auto;color:#222;line-height:1.6}")
	b.WriteString("h1{border-bottom:2px solid #6366f1;padding-bottom:8px}table{border-collapse:collapse;width:100%}")
	b.WriteString("td,th{border:1px solid #ddd;padding:8px;text-align:left}th{background:#f5f5f5}")
	b.WriteString(".meta{color:#666;font-size:14px}.bar{height:20px;background:#e5e7eb;border-radius:4px;overflow:hidden}")
	b.WriteString(".bar>span{display:block;height:100%;background:#6366f1}</style></head><body>")
	b.WriteString("<h1>技能树进度报告</h1>")
	b.WriteString(fmt.Sprintf("<p class='meta'>技能树：%s · 领域：%s · 生成时间：%s</p>",
		escapeHTML(tree.Name), escapeHTML(tree.Domain), time.Now().Format("2006-01-02 15:04")))
	b.WriteString(fmt.Sprintf("<p>总进度：<b>%d%%</b> (%d/%d 节点已掌握)</p>",
		stats.Percentage, stats.Mastered, stats.TotalNodes))
	b.WriteString("<div class='bar'><span style='width:" + fmt.Sprintf("%d", stats.Percentage) + "%'></span></div>")
	b.WriteString("<h2>状态分布</h2><table><tr><th>状态</th><th>数量</th></tr>")
	for _, st := range models.NodeStatuses() {
		b.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%d</td></tr>", statusLabel(st), stats.StatusDist[st]))
	}
	b.WriteString("</table>")
	b.WriteString(fmt.Sprintf("<h2>学习时长</h2><p>累计 <b>%.2f</b> 小时，活跃 %d 天</p>",
		stats.TotalHours, stats.DaysActive))
	b.WriteString("<h2>技能节点</h2><table><tr><th>节点</th><th>状态</th><th>预计时长</th></tr>")
	for _, n := range flattenNodes(nodes) {
		b.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%d h</td></tr>",
			escapeHTML(n.Name), statusLabel(n.Status), n.EstimatedHours))
	}
	b.WriteString("</table>")
	b.WriteString("<p class='meta' style='margin-top:24px'>由 Skill Tree Tracker 生成</p>")
	b.WriteString("</body></html>")
	return b.String(), nil
}

// loadTreeWithNodes 加载树与节点并校验归属，复用于三种导出。
func (s *ExportService) loadTreeWithNodes(treeID, userID string) (*models.SkillTree, []models.SkillNode, error) {
	tree, err := s.treeRepo.FindByIDForUser(treeID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, ErrTreeNotFound
		}
		return nil, nil, err
	}
	nodes, err := s.nodeRepo.ListByTree(treeID)
	if err != nil {
		return nil, nil, err
	}
	return tree, nodes, nil
}

// nodeIDsOf 提取节点 ID 切片。
func nodeIDsOf(nodes []models.SkillNode) []string {
	ids := make([]string, 0, len(nodes))
	for i := range nodes {
		ids = append(ids, nodes[i].ID)
	}
	return ids
}

// flattenNodes 把节点树扁平化（仅根层排序），用于报告表格。简单实现：返回原列表顺序。
func flattenNodes(nodes []models.SkillNode) []models.SkillNode {
	return nodes
}

// statusLabel 状态码转中文标签。
func statusLabel(s string) string {
	switch s {
	case models.StatusNotStarted:
		return "未开始"
	case models.StatusLearning:
		return "学习中"
	case models.StatusMastered:
		return "已掌握"
	case models.StatusExpert:
		return "已精通"
	}
	return s
}

// escapeHTML 简易 HTML 转义，防止用户内容破坏报告结构。
func escapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// marshalIndent 用 encoding/json 序列化并缩进，封装于此避免 handler 重复。
func marshalIndent(v interface{}) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
