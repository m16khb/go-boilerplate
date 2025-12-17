// cmd/api/main.go
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	"go-boilerplate/config"
	_ "go-boilerplate/docs" // Swagger docs
	"go-boilerplate/internal/application/usecase"
	"go-boilerplate/internal/infrastructure/persistence/memory"
	"go-boilerplate/internal/interfaces/http/handler"
	"go-boilerplate/pkg/logger"
	"go-boilerplate/pkg/middleware"
)

// @title Go Boilerplate API
// @version 1.0
// @description 중규모 Go 프로젝트 보일러플레이트 API
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:38080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	// ============================================
	// 설정 로드
	// ============================================
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("설정 로드 실패: %v\n", err)
		os.Exit(1)
	}

	// ============================================
	// 로거 초기화
	// ============================================
	if err := logger.Init(&cfg.Logging); err != nil {
		fmt.Printf("로거 초기화 실패: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("애플리케이션 시작",
		zap.String("app", cfg.App.Name),
		zap.String("version", cfg.App.Version),
		zap.String("environment", cfg.Server.Environment),
	)

	// ============================================
	// Gin 모드 설정
	// ============================================
	gin.SetMode(cfg.Server.GinMode)

	// ============================================
	// 의존성 주입 (Dependency Injection)
	// ============================================

	// Infrastructure Layer
	userRepo := memory.NewUserRepository()

	// Application Layer
	userUseCase := usecase.NewUserUseCase(userRepo)

	// Interface Layer
	userHandler := handler.NewUserHandler(userUseCase)

	// ============================================
	// Router 설정
	// ============================================
	r := gin.New()

	// 미들웨어 적용
	r.Use(middleware.Recovery()) // 패닉 복구
	r.Use(middleware.Logger())   // 요청 로깅
	r.Use(middleware.CORS(&cfg.CORS))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":      "ok",
			"environment": cfg.Server.Environment,
			"version":     cfg.App.Version,
		})
	})

	// Swagger UI (개발/스테이징 환경에서만)
	if !cfg.IsProduction() {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// API v1 그룹
	v1 := r.Group("/api/v1")
	{
		userHandler.RegisterRoutes(v1)
	}

	// ============================================
	// 서버 설정
	// ============================================
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// ============================================
	// 서버 시작 (Graceful Shutdown 지원)
	// ============================================
	go func() {
		logger.Info("서버 시작",
			zap.Int("port", cfg.Server.Port),
			zap.String("swagger", fmt.Sprintf("http://localhost:%d/swagger/index.html", cfg.Server.Port)),
		)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("서버 시작 실패", zap.Error(err))
		}
	}()

	// ============================================
	// Graceful Shutdown
	// ============================================
	quit := make(chan os.Signal, 12)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("서버 종료 시작...")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("서버 강제 종료", zap.Error(err))
	}

	logger.Info("서버 종료 완료")
}
