package service

import (
	"errors"

	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
)

// LogService 学习日志业务，单一职责：日志的新增与查询的业务规则编排。
type LogService struct {
	logRepo  *repository.LogRepository
	nodeRepo *repository.NodeRepository
	treeRepo *repository.SkillTreeRepository
}

func NewLogService(
	logRepo *repository.LogRepository,
	nodeRepo *repository.NodeRepository,
	treeRepo *repository.SkillTreeRepository,
) *LogService {
	return &LogService{logRepo: logRepo, nodeRepo: nodeRepo, treeRepo: treeRepo}
}

// AddLog 新增学习日志。需校验节点归属当前用户。
func (s *LogService) AddLog(nodeID, userID string, req dto.CreateLogRequest) (*dto.LogResponse, error) {
	// 复用 tree service 的归属校验逻辑会形成循环依赖，这里直接组合 repo 校验。
	node, err := s.nodeRepo.FindByID(nodeID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}
	if _, err := s.treeRepo.FindByIDForUser(node.TreeID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}
	log := &models.LearningLog{
		NodeID:  nodeID,
		UserID:  userID,
		Hours:   req.Hours,
		Content: req.Content,
	}
	if err := s.logRepo.Create(log); err != nil {
		return nil, err
	}
	return &dto.LogResponse{
		ID: log.ID, NodeID: log.NodeID, Hours: log.Hours,
		Content: log.Content, CreatedAt: log.CreatedAt,
	}, nil
}

// ListByNode 获取节点学习日志。
func (s *LogService) ListByNode(nodeID, userID string) ([]dto.LogResponse, error) {
	node, err := s.nodeRepo.FindByID(nodeID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}
	if _, err := s.treeRepo.FindByIDForUser(node.TreeID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}
	logs, err := s.logRepo.ListByNodeForUser(nodeID, userID)
	if err != nil {
		return nil, err
	}
	return toLogResponses(logs), nil
}

// ListByTree 获取整棵树的学习日志（进度时间线用）。
func (s *LogService) ListByTree(treeID, userID string) ([]dto.LogResponse, error) {
	if _, err := s.treeRepo.FindByIDForUser(treeID, userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTreeNotFound
		}
		return nil, err
	}
	ids, err := s.nodeRepo.NodeIDsByTree(treeID)
	if err != nil {
		return nil, err
	}
	logs, err := s.logRepo.ListByTree(ids)
	if err != nil {
		return nil, err
	}
	return toLogResponses(logs), nil
}

// toLogResponses 模型切片转 DTO 切片，复用工具。
func toLogResponses(logs []models.LearningLog) []dto.LogResponse {
	out := make([]dto.LogResponse, 0, len(logs))
	for i := range logs {
		l := &logs[i]
		out = append(out, dto.LogResponse{
			ID: l.ID, NodeID: l.NodeID, Hours: l.Hours,
			Content: l.Content, CreatedAt: l.CreatedAt,
		})
	}
	return out
}
