package handler

import (
	"github.com/gin-gonic/gin"

	authapp "handoff-med-sys/internal/application/auth"
	"handoff-med-sys/internal/interfaces/api/middleware"
	"handoff-med-sys/pkg/response"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService *authapp.Service
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService *authapp.Service) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Login 登录
// @Summary 用户登录
// @Description 使用用户名和密码登录系统
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body authapp.LoginRequest true "登录请求"
// @Success 200 {object} response.Response{data=authapp.LoginResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req authapp.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	result, err := h.authService.Login(c.Request.Context(), &req, c.ClientIP())
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}

// Logout 登出
// @Summary 用户登出
// @Description 登出当前用户，使 Token 失效
// @Tags 认证
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	claims := middleware.GetCurrentUser(c)
	if claims == nil {
		response.Unauthorized(c, "未登录")
		return
	}

	if err := h.authService.Logout(c.Request.Context(), claims.RegisteredClaims.ID); err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c)
}

// Refresh 刷新 Token
// @Summary 刷新 Token
// @Description 使用 Refresh Token 获取新的 Access Token
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body authapp.RefreshRequest true "刷新请求"
// @Success 200 {object} response.Response{data=auth.TokenPair}
// @Failure 401 {object} response.Response
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req authapp.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误")
		return
	}

	result, err := h.authService.Refresh(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, result)
}

// Me 获取当前用户信息
// @Summary 获取当前用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 认证
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=authapp.UserInfo}
// @Failure 401 {object} response.Response
// @Router /api/v1/auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	claims := middleware.GetCurrentUser(c)
	if claims == nil {
		response.Unauthorized(c, "未登录")
		return
	}

	user, err := h.authService.GetCurrentUser(c.Request.Context(), claims.UserID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, user)
}
