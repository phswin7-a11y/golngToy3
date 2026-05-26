package routes

import (
	"golangToy3/handlers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 는 모든 라우트를 설정합니다
func SetupRoutes(
	router *gin.Engine,
	userHandler *handlers.UserHandler,
	boardHandler *handlers.BoardHandler,
	commentHandler *handlers.CommentHandler,
) {
	// 모든 라우트 그룹 등록
	UserRoutes(router, userHandler)
	BoardRoutes(router, boardHandler)
	CommentRoutes(router, commentHandler)
}
