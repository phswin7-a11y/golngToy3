package routes

import (
	"golangToy3/handlers"

	"github.com/gin-gonic/gin"
)

// AuthRoutes 는 인증 관련 라우트를 등록합니다
func AuthRoutes(router *gin.Engine, authHandler *handlers.AuthHandler) {
	authGroup := router.Group("/api/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.RefreshToken)
	}
}
