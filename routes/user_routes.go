package routes

import (
	"golangToy3/handlers"

	"github.com/gin-gonic/gin"
)

// UserRoutes 는 사용자 관련 라우트를 등록합니다
func UserRoutes(router *gin.Engine, userHandler *handlers.UserHandler) {
	// 사용자 라우트 그룹
	userGroup := router.Group("/api/users")
	{
		// 사용자 생성
		userGroup.POST("", userHandler.CreateUser)

		// 모든 사용자 조회
		userGroup.GET("", userHandler.GetAllUsers)

		// 특정 사용자 조회
		userGroup.GET("/:userId", userHandler.GetUser)

		// 특정 사용자 수정
		userGroup.PUT("/:userId", userHandler.UpdateUser)

		// 특정 사용자 삭제
		userGroup.DELETE("/:userId", userHandler.DeleteUser)
	}
}
