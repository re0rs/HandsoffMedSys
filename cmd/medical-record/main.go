package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"handoff-med-sys/internal/application/ai"
	apptapp "handoff-med-sys/internal/application/appointment"
	authapp "handoff-med-sys/internal/application/auth"
	fuapp "handoff-med-sys/internal/application/followup"
	"handoff-med-sys/internal/infrastructure/persistence/postgres"
	"handoff-med-sys/internal/infrastructure/persistence/redis"
	"handoff-med-sys/internal/interfaces/api/handler"
	"handoff-med-sys/internal/interfaces/api/router"
	"handoff-med-sys/pkg/auth"
	"handoff-med-sys/pkg/config"
	"handoff-med-sys/pkg/llm"
	"handoff-med-sys/pkg/logger"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	log, err := logger.New(cfg.Log.Level, cfg.Log.Format, cfg.App.Name+"-medical-record")
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting medical-record service",
		"version", Version,
		"build_time", BuildTime,
	)

	// 初始化数据库
	db, err := postgres.New(&cfg.Database, log)
	if err != nil {
		log.Fatal("Failed to connect to database", "error", err)
	}
	defer db.Close()

	// 初始化 Redis
	cache, err := redis.New(&cfg.Redis, log)
	if err != nil {
		log.Fatal("Failed to connect to Redis", "error", err)
	}
	defer cache.Close()

	// 初始化服务
	jwtService := auth.NewJWTService(&cfg.JWT)
	doctorRepo := postgres.NewDoctorRepository(db)
	authService := authapp.NewService(doctorRepo, jwtService, cache, log)

	// 初始化LLM客户端和AI服务
	var aiHandler *handler.AIHandler
	if cfg.LLM.APIKey != "" {
		llmClient, err := llm.NewClient(&llm.Config{
			Provider:    cfg.LLM.Provider,
			APIKey:      cfg.LLM.APIKey,
			BaseURL:     cfg.LLM.BaseURL,
			Model:       cfg.LLM.Model,
			Temperature: cfg.LLM.Temperature,
			MaxTokens:   cfg.LLM.MaxTokens,
			Timeout:     cfg.LLM.Timeout,
		})
		if err != nil {
			log.Warn("Failed to initialize LLM client, AI features will be disabled", "error", err)
		} else {
			aiService := ai.NewService(llmClient)
			aiHandler = handler.NewAIHandler(aiService)
			log.Info("LLM client initialized", "provider", cfg.LLM.Provider)
		}
	} else {
		log.Warn("LLM API key not configured, AI features will be disabled")
	}

	// 初始化处理器
	authHandler := handler.NewAuthHandler(authService)

	// 初始化预约服务和处理器
	appointmentRepo := postgres.NewAppointmentRepository(db)
	appointmentService := apptapp.NewService(appointmentRepo, log)
	appointmentHandler := handler.NewAppointmentHandler(appointmentService)

	// 初始化复诊提醒服务和处理器
	followUpRepo := postgres.NewFollowUpRepository(db)
	followUpService := fuapp.NewService(followUpRepo, log)
	followUpHandler := handler.NewFollowUpHandler(followUpService)

	// 初始化路由
	r := router.NewRouterWithDeps(&router.RouterDeps{
		Config:             cfg,
		Log:                log,
		JWTService:         jwtService,
		AuthHandler:        authHandler,
		AIHandler:          aiHandler,
		AppointmentHandler: appointmentHandler,
		FollowUpHandler:    followUpHandler,
	})

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// 启动服务器（非阻塞）
	go func() {
		log.Info("HTTP server starting", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("HTTP server error", "error", err)
			os.Exit(1)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	log.Info("Server exited")
}
