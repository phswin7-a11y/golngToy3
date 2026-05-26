package main

import (
	"golangToy3/config"
	"golangToy3/handlers"
	"golangToy3/repositories"
	"golangToy3/routes"
	"golangToy3/services"
	"log"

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
	// 데이터베이스 연결
	db := config.GetDB()
	if db == nil {
		log.Fatal("데이터베이스 연결에 실패했습니다")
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
	routes.SetupRoutes(router, userHandler, boardHandler, commentHandler, authHandler)

	// 서버 시작
	log.Println("서버가 포트 8080에서 시작되었습니다")
	log.Println("Swagger UI: http://localhost:8080/swagger/index.html")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("서버 실행 중 오류 발생: %v", err)
	}
}
