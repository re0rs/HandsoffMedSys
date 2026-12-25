package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"handoff-med-sys/internal/domain/entity"
	"handoff-med-sys/pkg/auth"
	"handoff-med-sys/pkg/response"
)

// RequirePermission 要求指定权限的中间件
func RequirePermission(permission auth.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetCurrentUser(c)
		if claims == nil {
			response.Unauthorized(c, "未登录")
			c.Abort()
			return
		}

		if !auth.HasPermission(claims.Role, permission) {
			response.Forbidden(c, "权限不足")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyPermission 要求任一权限的中间件
func RequireAnyPermission(permissions ...auth.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetCurrentUser(c)
		if claims == nil {
			response.Unauthorized(c, "未登录")
			c.Abort()
			return
		}

		if !auth.HasAnyPermission(claims.Role, permissions...) {
			response.Forbidden(c, "权限不足")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAllPermissions 要求所有权限的中间件
func RequireAllPermissions(permissions ...auth.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetCurrentUser(c)
		if claims == nil {
			response.Unauthorized(c, "未登录")
			c.Abort()
			return
		}

		if !auth.HasAllPermissions(claims.Role, permissions...) {
			response.Forbidden(c, "权限不足")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole 要求指定角色的中间件
func RequireRole(roles ...entity.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetCurrentUser(c)
		if claims == nil {
			response.Unauthorized(c, "未登录")
			c.Abort()
			return
		}

		for _, role := range roles {
			if claims.Role == role {
				c.Next()
				return
			}
		}

		response.Forbidden(c, "角色权限不足")
		c.Abort()
	}
}

// RequireAdmin 要求管理员角色
func RequireAdmin() gin.HandlerFunc {
	return RequireRole(entity.RoleAdmin)
}

// RequireDirectorOrAdmin 要求主任或管理员角色
func RequireDirectorOrAdmin() gin.HandlerFunc {
	return RequireRole(entity.RoleAdmin, entity.RoleDirector)
}

// RequireSameDepartment 要求同一科室（或管理员）
func RequireSameDepartment(getDepartmentID func(c *gin.Context) uuid.UUID) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetCurrentUser(c)
		if claims == nil {
			response.Unauthorized(c, "未登录")
			c.Abort()
			return
		}

		// 管理员可以访问所有科室
		if claims.Role == entity.RoleAdmin {
			c.Next()
			return
		}

		targetDeptID := getDepartmentID(c)
		if targetDeptID == uuid.Nil {
			c.Next()
			return
		}

		if claims.DepartmentID != targetDeptID {
			response.Forbidden(c, "只能访问本科室数据")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireSelfOrAdmin 要求本人或管理员
func RequireSelfOrAdmin(getUserID func(c *gin.Context) uuid.UUID) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetCurrentUser(c)
		if claims == nil {
			response.Unauthorized(c, "未登录")
			c.Abort()
			return
		}

		// 管理员可以访问所有用户
		if claims.Role == entity.RoleAdmin {
			c.Next()
			return
		}

		targetUserID := getUserID(c)
		if targetUserID == uuid.Nil {
			c.Next()
			return
		}

		if claims.UserID != targetUserID {
			response.Forbidden(c, "只能访问自己的数据")
			c.Abort()
			return
		}

		c.Next()
	}
}
