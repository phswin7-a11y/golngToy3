package main

import (
	"log/slog"
	"os"

	"golangToy3/config"
	"golangToy3/handlers"
	"golangToy3/repositories"
	"golangToy3/routes"
	"golangToy3/services"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title GolangToy3 API
// @version 1.0
// @description 사용자, 게시글, 댓글을 관리하는 RESTful API
// @host localhost:8080
// @BasePath /
func main() {
	earlyLogger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{AddSource: true}))
	slog.SetDefault(earlyLogger)

	if err := config.LoadEnv(); err != nil {
		slog.Error("ENV 로드 실패", "error", err)
		os.Exit(1)
	}

	logger := config.NewLogger()
	slog.SetDefault(logger)

	if config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// 데이터베이스 연결
	db, err := config.GetDB()
	if err != nil {
		logger.Error("데이터베이스 연결 실패", "error", err)
		os.Exit(1)
	}

	// Repository 생성
	userRepo := repositories.NewUserRepository(db)
	boardRepo := repositories.NewBoardRepository(db)
	commentRepo := repositories.NewCommentRepository(db)

	// Service 생성
	userService := services.NewUserService(db, userRepo)
	authService := services.NewAuthService(userRepo)
	boardService := services.NewBoardService(db, boardRepo, userRepo)
	commentService := services.NewCommentService(db, commentRepo, boardRepo, userRepo)

	// Handler 생성
	userHandler := handlers.NewUserHandler(userService)
	authHandler := handlers.NewAuthHandler(authService)
	boardHandler := handlers.NewBoardHandler(boardService)
	commentHandler := handlers.NewCommentHandler(commentService)

	// Gin 라우터 초기화
	router := gin.Default()

	// Swagger 설정
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 라우트 설정
	routes.SetupRoutes(router, userHandler, boardHandler, commentHandler, authHandler, userRepo)

	// 서버 시작
	logger.Info("서버 시작", "port", config.ServerPort(), "env", config.AppEnv())
	logger.Info("Swagger UI", "url", "http://localhost:"+config.ServerPort()+"/swagger/index.html")
	if err := router.Run(":" + config.ServerPort()); err != nil {
		logger.Error("서버 실행 중 오류 발생", "error", err)
	}
}
