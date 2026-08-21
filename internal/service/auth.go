// Package service 业务逻辑层。每个文件对应一个领域，单一职责：编排 repository 完成业务规则，
// 不直接接触 *gorm.DB，也不关心 HTTP 上下文。
package service

import (
	"errors"

	"github.com/tog/skill-tracker/internal/dto"
	"github.com/tog/skill-tracker/internal/models"
	"github.com/tog/skill-tracker/internal/repository"
	"github.com/tog/skill-tracker/internal/utils"
)

// AuthService 认证业务，单一职责：注册/登录/资料编辑的业务规则编排。
type AuthService struct {
	userRepo *repository.UserRepository
	jwt      *utils.JWTManager
}

// NewAuthService 构造，依赖注入。
func NewAuthService(userRepo *repository.UserRepository, jwt *utils.JWTManager) *AuthService {
	return &AuthService{userRepo: userRepo, jwt: jwt}
}

// 业务错误，集中定义便于 handler 转换 HTTP 状态。
var (
	ErrEmailExists       = errors.New("邮箱已被注册")
	ErrInvalidCredential = errors.New("邮箱或密码错误")
)

// Register 注册：校验邮箱唯一、哈希密码、落库、签发 token。
func (s *AuthService) Register(req dto.RegisterRequest) (*dto.AuthResponse, error) {
	exists, err := s.userRepo.EmailExists(req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailExists
	}
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	user := &models.User{
		Email:        req.Email,
		PasswordHash: hash,
		Name:         req.Name,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	token, err := s.jwt.Generate(user.ID)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{
		Token: token, UserID: user.ID, Email: user.Email, Name: user.Name,
	}, nil
}

// Login 登录：校验密码、签发 token。
func (s *AuthService) Login(req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredential
		}
		return nil, err
	}
	if !utils.CheckPassword(user.PasswordHash, req.Password) {
		return nil, ErrInvalidCredential
	}
	token, err := s.jwt.GenerateWithExpiry(user.ID, req.SessionHours)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{
		Token: token, UserID: user.ID, Email: user.Email, Name: user.Name,
	}, nil
}

// Profile 获取个人资料。
func (s *AuthService) Profile(userID string) (*dto.UserProfile, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	return &dto.UserProfile{ID: user.ID, Email: user.Email, Name: user.Name}, nil
}

// UpdateProfile 更新个人资料（仅用户名）。
func (s *AuthService) UpdateProfile(userID string, req dto.UpdateProfileRequest) error {
	return s.userRepo.UpdateName(userID, req.Name)
}
