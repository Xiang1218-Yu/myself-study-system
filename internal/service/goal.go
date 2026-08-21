package service

import (
	"errors"
	"time"

	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
)

// GoalService 学习目标业务，单一职责：目标的增删改查与进度计算。
type GoalService struct {
	goalRepo *repository.GoalRepository
	nodeRepo *repository.NodeRepository
	treeRepo *repository.SkillTreeRepository
}

func NewGoalService(
	goalRepo *repository.GoalRepository,
	nodeRepo *repository.NodeRepository,
	treeRepo *repository.SkillTreeRepository,
) *GoalService {
	return &GoalService{goalRepo: goalRepo, nodeRepo: nodeRepo, treeRepo: treeRepo}
}

// 业务错误。
var (
	ErrGoalNotFound      = errors.New("学习目标不存在")
	ErrInvalidDate       = errors.New("目标日期格式非法，应为 YYYY-MM-DD")
	ErrInvalidGoalStatus = errors.New("非法的目标状态")
)

// CreateGoal 创建目标，校验关联节点都属当前用户。
func (s *GoalService) CreateGoal(userID string, req dto.CreateGoalRequest) (*dto.GoalResponse, error) {
	var targetDate *time.Time
	if req.TargetDate != "" {
		t, err := time.Parse("2006-01-02", req.TargetDate)
		if err != nil {
			return nil, ErrInvalidDate
		}
		// 截断到日，避免带时分
		day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
		targetDate = &day
	}
	if err := s.validateNodeOwnership(req.NodeIDs, userID); err != nil {
		return nil, err
	}
	goal := &models.Goal{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		TargetDate:  targetDate,
		Status:      models.GoalActive,
	}
	if err := s.goalRepo.Create(goal, req.NodeIDs); err != nil {
		return nil, err
	}
	return s.toResponse(goal, req.NodeIDs)
}

// ListGoals 列出用户目标，含进度。
func (s *GoalService) ListGoals(userID string) ([]dto.GoalResponse, error) {
	goals, err := s.goalRepo.ListByUser(userID)
	if err != nil {
		return nil, err
	}
	for i := range goals {
		if goals[i].OwnedBy(userID) {
			goals[i].OwnerHint = userID
		}
	}
	out := make([]dto.GoalResponse, 0, len(goals))
	for i := range goals {
		g := &goals[i]
		nodeIDs, err := s.goalRepo.NodeIDs(g.ID)
		if err != nil {
			return nil, err
		}
		resp, err := s.toResponse(g, nodeIDs)
		if err != nil {
			return nil, err
		}
		out = append(out, *resp)
	}
	return out, nil
}

// UpdateGoal 更新目标，字段都可选。
func (s *GoalService) UpdateGoal(id, userID string, req dto.UpdateGoalRequest) error {
	fields := make(map[string]interface{})
	if req.Title != nil {
		fields["title"] = *req.Title
	}
	if req.Description != nil {
		fields["description"] = *req.Description
	}
	if req.TargetDate != nil {
		if *req.TargetDate == "" {
			fields["target_date"] = nil
		} else {
			t, err := time.Parse("2006-01-02", *req.TargetDate)
			if err != nil {
				return ErrInvalidDate
			}
			day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
			fields["target_date"] = day
		}
	}
	if req.Status != nil {
		if !isValidGoalStatus(*req.Status) {
			return ErrInvalidGoalStatus
		}
		fields["status"] = *req.Status
	}
	// 校验关联节点归属
	if req.NodeIDs != nil {
		if err := s.validateNodeOwnership(req.NodeIDs, userID); err != nil {
			return err
		}
	}
	err := s.goalRepo.Update(id, userID, fields, req.NodeIDs, req.NodeIDs != nil)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrGoalNotFound
	}
	return err
}

// DeleteGoal 删除目标。
func (s *GoalService) DeleteGoal(id, userID string) error {
	err := s.goalRepo.Delete(id, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrGoalNotFound
	}
	return err
}

// toResponse 模型转响应，并计算进度（关联节点中已掌握+已精深的比例）。
func (s *GoalService) toResponse(goal *models.Goal, nodeIDs []string) (*dto.GoalResponse, error) {
	resp := &dto.GoalResponse{
		ID:          goal.ID,
		Title:       goal.Title,
		Description: goal.Description,
		TargetDate:  nil,
		Status:      goal.Status,
		NodeIDs:     nodeIDs,
		Total:       len(nodeIDs),
	}
	if goal.TargetDate != nil {
		d := goal.TargetDate.Format("2006-01-02")
		resp.TargetDate = &d
	}
	if len(nodeIDs) == 0 {
		return resp, nil
	}
	statuses, err := s.goalRepo.NodeStatuses(nodeIDs)
	if err != nil {
		return nil, err
	}
	completed := 0
	for _, nid := range nodeIDs {
		if st := statuses[nid]; st == models.StatusMastered || st == models.StatusExpert {
			completed++
		}
	}
	resp.Completed = completed
	if resp.Total > 0 {
		resp.Percentage = completed * 100 / resp.Total
	}
	return resp, nil
}

// validateNodeOwnership 校验给定节点 ID 都属于当前用户（避免关联别人的节点）。
func (s *GoalService) validateNodeOwnership(nodeIDs []string, userID string) error {
	for _, nid := range nodeIDs {
		node, err := s.nodeRepo.FindByID(nid)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNodeNotFound
			}
			return err
		}
		if _, err := s.treeRepo.FindByIDForUser(node.TreeID, userID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNodeNotFound
			}
			return err
		}
	}
	return nil
}

// isValidGoalStatus 校验目标状态合法。
func isValidGoalStatus(s string) bool {
	return s == models.GoalActive || s == models.GoalCompleted || s == models.GoalExpired
}
