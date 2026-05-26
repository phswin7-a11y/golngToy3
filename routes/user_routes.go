package routes

import (
	"golangToy3/handlers"

	"github.com/gin-gonic/gin"
)

// UserRoutes 는 사용자 관련 라우트를 등록합니다
func UserRoutes(router *gin.Engine, protected *gin.RouterGroup, userHandler *handlers.UserHandler) {
	// 사용자 생성은 공개 라우트
	router.POST("/api/users", userHandler.CreateUser)

	// 인증된 사용자 라우트
	userGroup := protected.Group("/users")
	{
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
