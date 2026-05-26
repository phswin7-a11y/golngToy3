package middlewares

import (
	"errors"
	"net/http"
	"strings"

	"golangToy3/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware 는 JWT 액세스 토큰을 검증합니다
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := c.GetHeader("Authorization")
		if authorization == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Authorization 헤더가 필요합니다"})
			return
		}

		parts := strings.Fields(authorization)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Bearer 토큰이 필요합니다"})
			return
		}

		tokenString := parts[1]
		claims := &struct {
			UserIdx int    `json:"userIdx"`
			UserID  string `json:"userId"`
			jwt.RegisteredClaims
		}{}

		_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("유효하지 않은 토큰 서명입니다")
			}
			return []byte(config.JWTSigningKey()), nil
		})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "유효하지 않은 토큰입니다: " + err.Error()})
			return
		}

		c.Set("userIdx", claims.UserIdx)
		c.Set("userId", claims.UserID)
		c.Next()
	}
}
