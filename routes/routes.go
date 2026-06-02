package routes

import (
	"golangToy3/handlers"
	"golangToy3/middlewares"
	"golangToy3/repositories"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 는 모든 라우트를 설정합니다
func SetupRoutes(
	router *gin.Engine,
	userHandler *handlers.UserHandler,
	boardHandler *handlers.BoardHandler,
	commentHandler *handlers.CommentHandler,
	authHandler *handlers.AuthHandler,
	userRepo repositories.UserRepository,
) {
	// 인증 관련 라우트 등록
	AuthRoutes(router, authHandler)

	// 공개 라우트 및 인증된 라우트 그룹 등록
	protected := router.Group("/api")
	protected.Use(middlewares.AuthMiddlewareWithRefresh(userRepo))
	protected.Use(middlewares.ResponseWithTokensMiddleware())

	UserRoutes(router, protected, userHandler)
	BoardRoutes(protected, boardHandler)
	CommentRoutes(protected, commentHandler)
}
