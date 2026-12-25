package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/pkg/config"
	"handoff-med-sys/pkg/errors"
)

// Claims JWT 载荷
type Claims struct {
	UserID       uuid.UUID     `json:"user_id"`
	Username     string        `json:"username"`
	EmployeeNo   string        `json:"employee_no"`
	Name         string        `json:"name"`
	Role         entity.Role   `json:"role"`
	DepartmentID uuid.UUID     `json:"department_id"`
	TokenType    TokenType     `json:"token_type"`
	jwt.RegisteredClaims
}

// TokenType Token 类型
type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
)

// TokenPair Token 对
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

// JWTService JWT 服务
type JWTService struct {
	secretKey       []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
	issuer          string
}

// NewJWTService 创建 JWT 服务
func NewJWTService(cfg *config.JWTConfig) *JWTService {
	return &JWTService{
		secretKey:       []byte(cfg.Secret),
		accessTokenTTL:  cfg.AccessTokenTTL,
		refreshTokenTTL: cfg.RefreshTokenTTL,
		issuer:          cfg.Issuer,
	}
}

// GenerateTokenPair 生成 Token 对
func (s *JWTService) GenerateTokenPair(doctor *entity.Doctor) (*TokenPair, error) {
	now := time.Now()
	accessExpiresAt := now.Add(s.accessTokenTTL)
	refreshExpiresAt := now.Add(s.refreshTokenTTL)

	// 生成 Access Token
	accessToken, err := s.generateToken(doctor, TokenTypeAccess, accessExpiresAt)
	if err != nil {
		return nil, err
	}

	// 生成 Refresh Token
	refreshToken, err := s.generateToken(doctor, TokenTypeRefresh, refreshExpiresAt)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    accessExpiresAt,
		TokenType:    "Bearer",
	}, nil
}

// generateToken 生成单个 Token
func (s *JWTService) generateToken(doctor *entity.Doctor, tokenType TokenType, expiresAt time.Time) (string, error) {
	claims := &Claims{
		UserID:       doctor.ID,
		Username:     doctor.Username,
		EmployeeNo:   doctor.EmployeeNo,
		Name:         doctor.Name,
		Role:         doctor.Role,
		DepartmentID: doctor.DepartmentID,
		TokenType:    tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    s.issuer,
			Subject:   doctor.ID.String(),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.secretKey)
	if err != nil {
		return "", errors.Wrap(err, "TOKEN_GENERATION_ERROR", "生成 Token 失败")
	}

	return tokenString, nil
}

// ValidateToken 验证 Token
func (s *JWTService) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.secretKey, nil
	})

	if err != nil {
		if err == jwt.ErrTokenExpired {
			return nil, errors.ErrTokenExpired
		}
		return nil, errors.WrapWithStatus(err, "INVALID_TOKEN", "无效的 Token", 401)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.ErrInvalidToken
	}

	return claims, nil
}

// ValidateAccessToken 验证 Access Token
func (s *JWTService) ValidateAccessToken(tokenString string) (*Claims, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != TokenTypeAccess {
		return nil, errors.NewWithStatus("INVALID_TOKEN_TYPE", "无效的 Token 类型", 401)
	}

	return claims, nil
}

// ValidateRefreshToken 验证 Refresh Token
func (s *JWTService) ValidateRefreshToken(tokenString string) (*Claims, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != TokenTypeRefresh {
		return nil, errors.NewWithStatus("INVALID_TOKEN_TYPE", "无效的 Token 类型", 401)
	}

	return claims, nil
}

// RefreshAccessToken 使用 Refresh Token 刷新 Access Token
func (s *JWTService) RefreshAccessToken(refreshToken string, doctor *entity.Doctor) (*TokenPair, error) {
	// 验证 Refresh Token
	_, err := s.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}

	// 生成新的 Token 对
	return s.GenerateTokenPair(doctor)
}
