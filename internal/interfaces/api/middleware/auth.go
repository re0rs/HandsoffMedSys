package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"handoff-med-sys/pkg/auth"
	"handoff-med-sys/pkg/response"
)

const (
	// AuthorizationHeader Authorization 请求头
	AuthorizationHeader = "Authorization"
	// BearerPrefix Bearer 前缀
	BearerPrefix = "Bearer "
	// UserClaimsKey 用户信息上下文 Key
	UserClaimsKey = "user_claims"
)

// Auth 认证中间件
func Auth(jwtService *auth.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取 Authorization 头
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			response.Unauthorized(c, "缺少认证信息")
			c.Abort()
			return
		}

		// 检查 Bearer 前缀
		if !strings.HasPrefix(authHeader, BearerPrefix) {
			response.Unauthorized(c, "无效的认证格式")
			c.Abort()
			return
		}

		// 提取 Token
		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)
		if tokenString == "" {
			response.Unauthorized(c, "缺少 Token")
			c.Abort()
			return
		}

		// 验证 Token
		claims, err := jwtService.ValidateAccessToken(tokenString)
		if err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set(UserClaimsKey, claims)

		c.Next()
	}
}

// GetCurrentUser 从上下文获取当前用户
func GetCurrentUser(c *gin.Context) *auth.Claims {
	if claims, exists := c.Get(UserClaimsKey); exists {
		if userClaims, ok := claims.(*auth.Claims); ok {
			return userClaims
		}
	}
	return nil
}

// MustGetCurrentUser 从上下文获取当前用户（必须存在）
func MustGetCurrentUser(c *gin.Context) *auth.Claims {
	claims := GetCurrentUser(c)
	if claims == nil {
		panic("user claims not found in context")
	}
	return claims
}

// OptionalAuth 可选认证中间件（不强制要求登录）
func OptionalAuth(jwtService *auth.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			c.Next()
			return
		}

		if !strings.HasPrefix(authHeader, BearerPrefix) {
			c.Next()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)
		if tokenString == "" {
			c.Next()
			return
		}

		claims, err := jwtService.ValidateAccessToken(tokenString)
		if err == nil {
			c.Set(UserClaimsKey, claims)
		}

		c.Next()
	}
}
