package service

import (
	"errors"
	"time"

	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
)

// StatsService 统计与可视化业务，单一职责：聚合节点/日志数据生成统计结果。
type StatsService struct {
	treeRepo *repository.SkillTreeRepository
	nodeRepo *repository.NodeRepository
	logRepo  *repository.LogRepository
}

func NewStatsService(
	treeRepo *repository.SkillTreeRepository,
	nodeRepo *repository.NodeRepository,
	logRepo *repository.LogRepository,
) *StatsService {
	return &StatsService{treeRepo: treeRepo, nodeRepo: nodeRepo, logRepo: logRepo}
}

// Stats 计算技能树进度统计。对应 GET /trees/:id/stats。
func (s *StatsService) Stats(treeID, userID string, windowDays int) (*dto.StatsResponse, error) {
	if _, err := s.treeRepo.FindByIDForUser(treeID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTreeNotFound
		}
		return nil, err
	}
	nodes, err := s.nodeRepo.ListByTree(treeID)
	if err != nil {
		return nil, err
	}
	resp := &dto.StatsResponse{
		TreeID:     treeID,
		WindowDays: windowDays,
		TotalNodes: len(nodes),
		StatusDist: map[string]int{},
	}
	for i := range nodes {
		n := &nodes[i]
		resp.StatusDist[n.Status]++
		if n.Status == models.StatusMastered || n.Status == models.StatusExpert {
			resp.Mastered++
		}
	}
	if resp.TotalNodes > 0 {
		resp.Percentage = resp.Mastered * 100 / resp.TotalNodes
	}
	nodeIDs := make([]string, 0, len(nodes))
	for i := range nodes {
		nodeIDs = append(nodeIDs, nodes[i].ID)
	}
	// 累计时长
	hours, err := s.logRepo.SumHoursByNodes(nodeIDs)
	if err != nil {
		return nil, err
	}
	for _, h := range hours {
		resp.TotalHours += h
	}
	// 活跃天数
	days, err := s.logRepo.CountDaysActive(nodeIDs)
	if err != nil {
		return nil, err
	}
	resp.DaysActive = int(days)
	// 时间线窗口由入口传入；未提供时为零天。
	since := time.Now().AddDate(0, 0, -windowDays)
	rows, err := s.logRepo.TimelineByNodes(nodeIDs, since)
	if err != nil {
		return nil, err
	}
	resp.Timeline = make([]dto.TimelinePoint, 0, len(rows))
	for _, r := range rows {
		resp.Timeline = append(resp.Timeline, dto.TimelinePoint{Date: r.Date, Hours: r.Hours})
	}
	return resp, nil
}

// Radar 计算雷达图数据。以「二级节点（根的直接子节点）」为维度，
// 每个维度值为该子树下「已掌握+已精深」节点数占比 ×100。对应 GET /trees/:id/radar。
func (s *StatsService) Radar(treeID, userID string) (*dto.RadarResponse, error) {
	if _, err := s.treeRepo.FindByIDForUser(treeID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTreeNotFound
		}
		return nil, err
	}
	nodes, err := s.nodeRepo.ListByTree(treeID)
	if err != nil {
		return nil, err
	}
	resp := &dto.RadarResponse{TreeID: treeID}
	// 收集根节点下的二级分组（即 parent_id 为空 的节点的直接子节点）。
	// 若树是单层（根无子），则退化为用根节点本身作为维度。
	byParent := map[string][]models.SkillNode{}
	for i := range nodes {
		n := &nodes[i]
		if n.ParentID == nil || *n.ParentID == "" {
			continue // 根节点，待会儿找其子
		}
		byParent[*n.ParentID] = append(byParent[*n.ParentID], *n)
	}
	// 根节点 ID 列表
	roots := []models.SkillNode{}
	for i := range nodes {
		if nodes[i].ParentID == nil || *nodes[i].ParentID == "" {
			roots = append(roots, nodes[i])
		}
	}
	// 构建节点索引便于查后代
	byID := map[string]*models.SkillNode{}
	for i := range nodes {
		byID[nodes[i].ID] = &nodes[i]
	}
	descendantStatus := func(rootID string) (total, mastered int) {
		// BFS 收集所有后代（含根）
		queue := []string{rootID}
		visited := map[string]bool{}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if visited[cur] {
				continue
			}
			visited[cur] = true
			node := byID[cur]
			if node == nil {
				continue
			}
			total++
			if node.Status == models.StatusMastered || node.Status == models.StatusExpert {
				mastered++
			}
			// 找直接子节点
			for i := range nodes {
				if nodes[i].ParentID != nil && *nodes[i].ParentID == cur {
					queue = append(queue, nodes[i].ID)
				}
			}
		}
		return
	}
	// 维度：每个根节点作为一个雷达轴
	for _, root := range roots {
		total, mastered := descendantStatus(root.ID)
		val := 0
		if total > 0 {
			val = mastered * 100 / total
		}
		resp.Labels = append(resp.Labels, root.Name)
		resp.Values = append(resp.Values, float64(val))
	}
	// 无根节点时（理论上至少有树本身），给一个空维度避免前端空指针
	if len(resp.Labels) == 0 {
		resp.Labels = []string{"暂无节点"}
		resp.Values = []float64{0}
	}
	return resp, nil
}
