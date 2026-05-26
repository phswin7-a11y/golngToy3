package routes

import (
	"golangToy3/handlers"

	"github.com/gin-gonic/gin"
)

// BoardRoutes 는 게시글 관련 라우트를 등록합니다
func BoardRoutes(protected *gin.RouterGroup, boardHandler *handlers.BoardHandler) {
	// 게시글 라우트 그룹 (전체 게시글)
	boardGroup := protected.Group("/boards")
	{
		// 모든 게시글 조회
		boardGroup.GET("", boardHandler.GetAllBoards)

		// 특정 게시글 조회
		boardGroup.GET("/:boardId", boardHandler.GetBoard)

		// 특정 게시글 수정
		boardGroup.PUT("/:boardId/users/:userId", boardHandler.UpdateBoard)

		// 특정 게시글 삭제
		boardGroup.DELETE("/:boardId/users/:userId", boardHandler.DeleteBoard)
	}

	// 사용자 게시글 라우트 그룹
	userBoardGroup := protected.Group("/users/:userId/boards")
	{
		// 사용자 게시글 생성
		userBoardGroup.POST("", boardHandler.CreateBoard)

		// 사용자의 모든 게시글 조회
		userBoardGroup.GET("", boardHandler.GetBoardsByUserIdx)
	}
}
