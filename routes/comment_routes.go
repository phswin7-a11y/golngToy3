package routes

import (
	"golangToy3/handlers"

	"github.com/gin-gonic/gin"
)

// CommentRoutes 는 댓글 관련 라우트를 등록합니다
func CommentRoutes(router *gin.Engine, commentHandler *handlers.CommentHandler) {
	// 댓글 라우트 그룹 (전체 댓글)
	commentGroup := router.Group("/api/comments")
	{
		// 특정 댓글 조회
		commentGroup.GET("/:commentId", commentHandler.GetComment)

		// 특정 댓글 수정
		commentGroup.PUT("/:commentId/users/:userId", commentHandler.UpdateComment)

		// 특정 댓글 삭제
		commentGroup.DELETE("/:commentId/users/:userId", commentHandler.DeleteComment)
	}

	// 게시글의 댓글 라우트 그룹
	boardCommentGroup := router.Group("/api/boards/:boardId")
	{
		// 게시글의 댓글 조회
		boardCommentGroup.GET("/comments", commentHandler.GetCommentsByBoardID)
	}

	// 게시글에 댓글 생성 라우트
	createCommentGroup := router.Group("/api/boards/:boardId/users/:userId")
	{
		// 댓글 생성
		createCommentGroup.POST("/comments", commentHandler.CreateComment)
	}

	// 사용자의 댓글 라우트 그룹
	userCommentGroup := router.Group("/api/users/:userId")
	{
		// 사용자의 댓글 조회
		userCommentGroup.GET("/comments", commentHandler.GetCommentsByUserIdx)
	}
}
