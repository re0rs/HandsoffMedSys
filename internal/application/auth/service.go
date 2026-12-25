package auth

import (
	"context"

	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/internal/domain/repository"
	"handoff-med-sys/internal/infrastructure/persistence/redis"
	"handoff-med-sys/pkg/auth"
	"handoff-med-sys/pkg/errors"
	"handoff-med-sys/pkg/logger"
)

// Service 认证服务
type Service struct {
	doctorRepo repository.DoctorRepository
	jwtService *auth.JWTService
	cache      *redis.Client
	log        logger.Logger
}

// NewService 创建认证服务
func NewService(
	doctorRepo repository.DoctorRepository,
	jwtService *auth.JWTService,
	cache *redis.Client,
	log logger.Logger,
) *Service {
	return &Service{
		doctorRepo: doctorRepo,
		jwtService: jwtService,
		cache:      cache,
		log:        log,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	User  *UserInfo        `json:"user"`
	Token *auth.TokenPair  `json:"token"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID           uuid.UUID         `json:"id"`
	EmployeeNo   string            `json:"employee_no"`
	Username     string            `json:"username"`
	Name         string            `json:"name"`
	Gender       entity.Gender     `json:"gender"`
	Phone        string            `json:"phone"`
	Email        string            `json:"email"`
	Avatar       string            `json:"avatar"`
	DepartmentID uuid.UUID         `json:"department_id"`
	Department   *DepartmentInfo   `json:"department,omitempty"`
	Title        entity.DoctorTitle `json:"title"`
	Role         entity.Role       `json:"role"`
	Permissions  []auth.Permission `json:"permissions"`
}

// DepartmentInfo 科室信息
type DepartmentInfo struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}

// Login 登录
func (s *Service) Login(ctx context.Context, req *LoginRequest, clientIP string) (*LoginResponse, error) {
	// 查找用户
	doctor, err := s.doctorRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		s.log.Warn("Login failed: user not found",
			"username", req.Username,
			"ip", clientIP,
		)
		return nil, errors.ErrInvalidCredentials
	}

	// 检查账号状态
	if !doctor.IsActive() {
		s.log.Warn("Login failed: account disabled",
			"username", req.Username,
			"ip", clientIP,
		)
		return nil, errors.NewWithStatus("ACCOUNT_DISABLED", "账号已停用", 401)
	}

	// 验证密码
	if !doctor.CheckPassword(req.Password) {
		s.log.Warn("Login failed: invalid password",
			"username", req.Username,
			"ip", clientIP,
		)
		return nil, errors.ErrInvalidCredentials
	}

	// 生成 Token
	tokenPair, err := s.jwtService.GenerateTokenPair(doctor)
	if err != nil {
		s.log.Error("Login failed: token generation error",
			"username", req.Username,
			"error", err,
		)
		return nil, errors.ErrInternal
	}

	// 更新最后登录信息
	if err := s.doctorRepo.UpdateLastLogin(ctx, doctor.ID, clientIP); err != nil {
		s.log.Warn("Failed to update last login",
			"user_id", doctor.ID,
			"error", err,
		)
	}

	s.log.Info("User logged in",
		"user_id", doctor.ID,
		"username", doctor.Username,
		"ip", clientIP,
	)

	return &LoginResponse{
		User:  s.toUserInfo(doctor),
		Token: tokenPair,
	}, nil
}

// RefreshRequest 刷新 Token 请求
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Refresh 刷新 Token
func (s *Service) Refresh(ctx context.Context, req *RefreshRequest) (*auth.TokenPair, error) {
	// 验证 Refresh Token
	claims, err := s.jwtService.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	// 检查 Token 是否在黑名单
	blacklisted, err := s.isTokenBlacklisted(ctx, claims.ID)
	if err != nil {
		s.log.Warn("Failed to check token blacklist", "error", err)
	}
	if blacklisted {
		return nil, errors.NewWithStatus("TOKEN_REVOKED", "Token 已失效", 401)
	}

	// 查找用户
	doctor, err := s.doctorRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, errors.ErrInvalidToken
	}

	// 检查账号状态
	if !doctor.IsActive() {
		return nil, errors.NewWithStatus("ACCOUNT_DISABLED", "账号已停用", 401)
	}

	// 生成新 Token
	tokenPair, err := s.jwtService.GenerateTokenPair(doctor)
	if err != nil {
		return nil, errors.ErrInternal
	}

	return tokenPair, nil
}

// Logout 登出
func (s *Service) Logout(ctx context.Context, tokenID string) error {
	// 将 Token 加入黑名单
	if err := s.blacklistToken(ctx, tokenID); err != nil {
		s.log.Warn("Failed to blacklist token", "error", err)
	}
	return nil
}

// GetCurrentUser 获取当前用户信息
func (s *Service) GetCurrentUser(ctx context.Context, userID uuid.UUID) (*UserInfo, error) {
	doctor, err := s.doctorRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.toUserInfo(doctor), nil
}

// toUserInfo 转换为用户信息
func (s *Service) toUserInfo(doctor *entity.Doctor) *UserInfo {
	info := &UserInfo{
		ID:           doctor.ID,
		EmployeeNo:   doctor.EmployeeNo,
		Username:     doctor.Username,
		Name:         doctor.Name,
		Gender:       doctor.Gender,
		Phone:        doctor.Phone,
		Email:        doctor.Email,
		Avatar:       doctor.Avatar,
		DepartmentID: doctor.DepartmentID,
		Title:        doctor.Title,
		Role:         doctor.Role,
		Permissions:  auth.GetPermissions(doctor.Role),
	}

	if doctor.Department != nil {
		info.Department = &DepartmentInfo{
			ID:   doctor.Department.ID,
			Code: doctor.Department.Code,
			Name: doctor.Department.Name,
		}
	}

	return info
}

// blacklistToken 将 Token 加入黑名单
func (s *Service) blacklistToken(ctx context.Context, tokenID string) error {
	key := "token:blacklist:" + tokenID
	// 黑名单保留 7 天
	return s.cache.Set(ctx, key, "1", 7*24*60*60*1000000000)
}

// isTokenBlacklisted 检查 Token 是否在黑名单
func (s *Service) isTokenBlacklisted(ctx context.Context, tokenID string) (bool, error) {
	key := "token:blacklist:" + tokenID
	exists, err := s.cache.Exists(ctx, key)
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}
