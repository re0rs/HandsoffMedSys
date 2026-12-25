package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"handoff-med-sys/internal/interfaces/api/handler"
	"handoff-med-sys/internal/interfaces/api/middleware"
	"handoff-med-sys/pkg/auth"
	"handoff-med-sys/pkg/config"
	"handoff-med-sys/pkg/logger"
)

// RouterDeps 路由依赖
type RouterDeps struct {
	Config             *config.Config
	Log                logger.Logger
	JWTService         *auth.JWTService
	AuthHandler        *handler.AuthHandler
	AIHandler          *handler.AIHandler
	AppointmentHandler *handler.AppointmentHandler
	FollowUpHandler    *handler.FollowUpHandler
}

// NewRouter 创建路由
func NewRouter(cfg *config.Config, log logger.Logger) *gin.Engine {
	// 设置 Gin 模式
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// 全局中间件
	r.Use(middleware.Recovery(log))
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger(log))
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)

	// API v1 - 临时占位（完整路由需要依赖注入）
	v1 := r.Group("/api/v1")
	{
		v1.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data": gin.H{
					"status":  "ok",
					"version": cfg.App.Version,
				},
			})
		})
	}

	return r
}

// NewRouterWithDeps 使用依赖创建完整路由
func NewRouterWithDeps(deps *RouterDeps) *gin.Engine {
	cfg := deps.Config
	log := deps.Log

	// 设置 Gin 模式
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// 全局中间件
	r.Use(middleware.Recovery(log))
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger(log))
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)

	// API v1
	v1 := r.Group("/api/v1")
	{
		// 状态接口
		v1.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data": gin.H{
					"status":  "ok",
					"version": cfg.App.Version,
				},
			})
		})

		// 认证相关（无需认证）
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/login", deps.AuthHandler.Login)
			authGroup.POST("/refresh", deps.AuthHandler.Refresh)
		}

		// 需要认证的接口
		authRequired := v1.Group("")
		authRequired.Use(middleware.Auth(deps.JWTService))
		{
			// 认证相关（需要认证）
			authRequired.POST("/auth/logout", deps.AuthHandler.Logout)
			authRequired.GET("/auth/me", deps.AuthHandler.Me)

			// 患者相关（后续实现）
			// patients := authRequired.Group("/patients")
			// {
			// 	patients.GET("", patientHandler.List)
			// 	patients.GET("/:id", patientHandler.Get)
			// 	patients.POST("", patientHandler.Create)
			// 	patients.PUT("/:id", patientHandler.Update)
			// 	patients.GET("/:id/history", patientHandler.GetHistory)
			// }

			// 病历相关（后续实现）
			// records := authRequired.Group("/medical-records")
			// {
			// 	records.GET("", recordHandler.List)
			// 	records.GET("/:id", recordHandler.Get)
			// 	records.POST("", recordHandler.Create)
			// 	records.PUT("/:id", recordHandler.Update)
			// 	records.DELETE("/:id", recordHandler.Delete)
			// 	records.POST("/:id/generate-draft", recordHandler.GenerateDraft)
			// 	records.POST("/:id/review", recordHandler.Review)
			// 	records.POST("/:id/quality-check", recordHandler.QualityCheck)
			// }

			// AI 生成相关
			if deps.AIHandler != nil {
				aiGroup := authRequired.Group("/ai")
				{
					aiGroup.POST("/draft", deps.AIHandler.GenerateDraft)
					aiGroup.POST("/discharge-summary", deps.AIHandler.GenerateDischargeSummary)
					aiGroup.POST("/quality-check", deps.AIHandler.CheckQuality)
				}
			}

			// 预约相关
			if deps.AppointmentHandler != nil {
				appointments := authRequired.Group("/appointments")
				{
					appointments.GET("", deps.AppointmentHandler.List)
					appointments.POST("", deps.AppointmentHandler.Create)
					appointments.GET("/available-slots", deps.AppointmentHandler.GetAvailableSlots)
					appointments.GET("/:id", deps.AppointmentHandler.Get)
					appointments.PUT("/:id", deps.AppointmentHandler.Update)
					appointments.DELETE("/:id", deps.AppointmentHandler.Delete)
					appointments.POST("/:id/confirm", deps.AppointmentHandler.Confirm)
					appointments.POST("/:id/check-in", deps.AppointmentHandler.CheckIn)
					appointments.POST("/:id/complete", deps.AppointmentHandler.Complete)
					appointments.POST("/:id/cancel", deps.AppointmentHandler.Cancel)
				}
			}

			// 复诊提醒相关
			if deps.FollowUpHandler != nil {
				followUps := authRequired.Group("/follow-ups")
				{
					followUps.GET("", deps.FollowUpHandler.List)
					followUps.POST("", deps.FollowUpHandler.Create)
					followUps.GET("/upcoming", deps.FollowUpHandler.GetUpcoming)
					followUps.GET("/overdue", deps.FollowUpHandler.GetOverdue)
					followUps.GET("/statistics", deps.FollowUpHandler.GetStatistics)
					followUps.GET("/:id", deps.FollowUpHandler.Get)
					followUps.PUT("/:id", deps.FollowUpHandler.Update)
					followUps.DELETE("/:id", deps.FollowUpHandler.Delete)
					followUps.POST("/:id/send-reminder", deps.FollowUpHandler.SendReminder)
					followUps.POST("/:id/mark-scheduled", deps.FollowUpHandler.MarkScheduled)
					followUps.POST("/:id/complete", deps.FollowUpHandler.Complete)
					followUps.POST("/:id/cancel", deps.FollowUpHandler.Cancel)
				}
			}
		}
	}

	return r
}

// healthCheck 健康检查
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}

// readyCheck 就绪检查
func readyCheck(c *gin.Context) {
	// TODO: 检查数据库、Redis 等依赖
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}
