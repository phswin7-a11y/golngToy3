package middlewares

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golangToy3/config"
	"golangToy3/models"
	"golangToy3/repositories"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// authClaims 는 JWT 토큰에 포함될 사용자 정보 구조체입니다.
type authClaims struct {
	UserIdx int    `json:"userIdx"`
	UserID  string `json:"userId"`
	jwt.RegisteredClaims
}

// AuthMiddlewareWithRefresh 는 JWT 액세스 토큰을 검증하고,
// 액세스 토큰이 만료된 경우 리프레시 토큰을 확인하여 자동으로 새로운 토큰 쌍을 발급하는 미들웨어입니다.
func AuthMiddlewareWithRefresh(userRepo repositories.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := slog.Default()

		// 1. Authorization 헤더에서 Bearer 토큰 추출
		authorization := c.GetHeader("Authorization")
		if authorization == "" {
			logger.Warn("Authorization 헤더 없음", "path", c.Request.URL.Path, "method", c.Request.Method)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Authorization 헤더가 필요합니다"})
			return
		}

		parts := strings.Fields(authorization)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			logger.Warn("Bearer 토큰 형식 오류", "path", c.Request.URL.Path, "method", c.Request.Method)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Bearer 토큰이 필요합니다"})
			return
		}

		accessToken := parts[1]
		claims := &authClaims{}

		// 2. 액세스 토큰 검증 시도
		token, err := jwt.ParseWithClaims(accessToken, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("유효하지 않은 토큰 서명입니다")
			}
			return []byte(config.JWTSigningKey()), nil
		})

		// 3. 액세스 토큰이 유효하지 않거나 만료된 경우 리프레시 토큰 확인
		if err != nil || !token.Valid {
			logger.Warn("액세스 토큰 검증 실패 - 리프레시 토큰 시도",
				"path", c.Request.URL.Path,
				"method", c.Request.Method,
				"error", err)

			// 헤더에서 리프레시 토큰 추출
			refreshTokenHeader := c.GetHeader("X-Refresh-Token")
			if refreshTokenHeader == "" {
				logger.Error("리프레시 토큰 없음",
					"path", c.Request.URL.Path,
					"method", c.Request.Method)
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "유효하지 않은 토큰입니다. 리프레시 토큰이 필요합니다"})
				return
			}

			// 리프레시 토큰 검증
			refreshClaims := &authClaims{}
			refreshToken, err := jwt.ParseWithClaims(refreshTokenHeader, refreshClaims, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("유효하지 않은 리프레시 토큰 서명입니다")
				}
				return []byte(config.JWTSigningKey()), nil
			})

			if err != nil || !refreshToken.Valid {
				logger.Error("리프레시 토큰 검증 실패",
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
					"userID", refreshClaims.UserID,
					"error", err)
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "리프레시 토큰도 유효하지 않습니다"})
				return
			}

			logger.Info("리프레시 토큰 검증 성공",
				"path", c.Request.URL.Path,
				"method", c.Request.Method,
				"userID", refreshClaims.UserID)

			// 4. 리프레시 토큰이 유효하므로 새로운 액세스/리프레시 토큰 발급
			user, err := userRepo.GetUserByUserID(refreshClaims.UserID)
			if err != nil {
				logger.Error("사용자 조회 실패",
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
					"userID", refreshClaims.UserID,
					"error", err)
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "사용자를 찾을 수 없습니다"})
				return
			}

			newAccessToken, err := createAccessToken(user)
			if err != nil {
				logger.Error("액세스 토큰 생성 실패",
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
					"userID", user.UserID,
					"error", err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"success": false, "message": "토큰 생성 실패"})
				return
			}

			newRefreshToken, err := createRefreshToken(user)
			if err != nil {
				logger.Error("리프레시 토큰 생성 실패",
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
					"userID", user.UserID,
					"error", err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"success": false, "message": "토큰 생성 실패"})
				return
			}

			// 5. 발급된 새 토큰들을 Context에 저장 (이후 ResponseWithTokensMiddleware나 핸들러에서 사용)
			c.Set("newAccessToken", newAccessToken)
			c.Set("newRefreshToken", newRefreshToken)
			c.Set("tokenRefreshed", true)
			claims = refreshClaims // 이후 로직에서 사용할 claims 정보를 리프레시 토큰 정보로 교체

			logger.Info("토큰 갱신 완료",
				"path", c.Request.URL.Path,
				"method", c.Request.Method,
				"userID", user.UserID)
		} else {
			logger.Info("액세스 토큰 검증 성공",
				"path", c.Request.URL.Path,
				"method", c.Request.Method,
				"userID", claims.UserID)
		}

		// 공통 정보 Context에 설정
		c.Set("userIdx", claims.UserIdx)
		c.Set("userId", claims.UserID)
		c.Next()
	}
}

// AuthMiddleware 는 기본적인 JWT 검증만 수행하는 미들웨어입니다 (이전 버전 호환성용).
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := slog.Default()

		authorization := c.GetHeader("Authorization")
		if authorization == "" {
			logger.Warn("Authorization 헤더 없음",
				"path", c.Request.URL.Path,
				"method", c.Request.Method)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Authorization 헤더가 필요합니다"})
			return
		}

		parts := strings.Fields(authorization)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			logger.Warn("Bearer 토큰 형식 오류",
				"path", c.Request.URL.Path,
				"method", c.Request.Method)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Bearer 토큰이 필요합니다"})
			return
		}

		tokenString := parts[1]
		claims := &authClaims{}

		_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("유효하지 않은 토큰 서명입니다")
			}
			return []byte(config.JWTSigningKey()), nil
		})
		if err != nil {
			logger.Warn("JWT 토큰 검증 실패",
				"path", c.Request.URL.Path,
				"method", c.Request.Method,
				"error", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "유효하지 않은 토큰입니다: " + err.Error()})
			return
		}

		logger.Info("JWT 토큰 검증 성공",
			"path", c.Request.URL.Path,
			"method", c.Request.Method,
			"userID", claims.UserID)

		c.Set("userIdx", claims.UserIdx)
		c.Set("userId", claims.UserID)
		c.Next()
	}
}

// createAccessToken 은 사용자 정보를 바탕으로 액세스 토큰을 생성합니다.
func createAccessToken(user *models.User) (string, error) {
	claims := authClaims{
		UserIdx: user.UserIdx,
		UserID:  user.UserID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.AccessTokenTTL())),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.JWTSigningKey()))
}

// createRefreshToken 은 사용자 정보를 바탕으로 리프레시 토큰을 생성합니다.
func createRefreshToken(user *models.User) (string, error) {
	claims := authClaims{
		UserIdx: user.UserIdx,
		UserID:  user.UserID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.RefreshTokenTTL())),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.JWTSigningKey()))
}

// responseBodyWriter 는 응답 바디를 가로채기 위한 커스텀 ResponseWriter입니다.
type responseBodyWriter struct {
	gin.ResponseWriter
	body   *bytes.Buffer // 응답 내용을 저장할 버퍼
	status int           // 응답 상태 코드
}

func (w *responseBodyWriter) Write(data []byte) (int, error) {
	return w.body.Write(data)
}

func (w *responseBodyWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func (w *responseBodyWriter) WriteHeader(code int) {
	w.status = code
}

func (w *responseBodyWriter) WriteHeaderNow() {
	if w.status == 0 {
		w.status = http.StatusOK
	}
}

func (w *responseBodyWriter) Status() int {
	if w.status != 0 {
		return w.status
	}
	return w.ResponseWriter.Status()
}

// ResponseWithTokensMiddleware 는 실제 응답이 클라이언트에게 전달되기 전,
// Context에 새로 생성된 토큰이 있다면 이를 헤더와 JSON 바디에 자동으로 주입하는 역할을 합니다.
func ResponseWithTokensMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 응답 바디를 캡처하기 위해 커스텀 Writer로 교체
		bw := &responseBodyWriter{ResponseWriter: c.Writer, body: bytes.NewBuffer(nil)}
		c.Writer = bw

		// 2. 다음 핸들러 또는 미들웨어 수행 (비즈니스 로직 실행)
		c.Next()

		logger := slog.Default()
		tokenRefreshed := false

		// 3. 비즈니스 로직 수행 후, Context에 새 토큰이 있는지 확인하여 헤더에 추가
		if newAccessToken, exists := c.Get("newAccessToken"); exists {
			if token, ok := newAccessToken.(string); ok {
				c.Header("X-New-Access-Token", token)
				tokenRefreshed = true
			}
		}

		if newRefreshToken, exists := c.Get("newRefreshToken"); exists {
			if token, ok := newRefreshToken.(string); ok {
				c.Header("X-New-Refresh-Token", token)
			}
		}

		if refreshed, exists := c.Get("tokenRefreshed"); exists {
			if r, ok := refreshed.(bool); ok && r {
				c.Header("X-Token-Refreshed", "true")
				if tokenRefreshed {
					userID, _ := c.Get("userId")
					logger.Debug("응답 헤더에 새 토큰 추가",
						"path", c.Request.URL.Path,
						"method", c.Request.Method,
						"userID", userID)
				}
			}
		}

		// 4. JSON 응답인 경우, 바디 안에 토큰 정보를 주입
		var responseBody = bw.body.Bytes()
		if len(responseBody) > 0 && strings.Contains(bw.Header().Get("Content-Type"), "application/json") {
			var payload map[string]interface{}
			// 기존 응답 바디를 map으로 역직렬화
			if err := json.Unmarshal(responseBody, &payload); err == nil {
				updated := false

				// Context에서 새 토큰 정보를 꺼내 map에 추가
				if newAccessToken, exists := c.Get("newAccessToken"); exists {
					if token, ok := newAccessToken.(string); ok {
						payload["accessToken"] = token
						updated = true
					}
				}
				if newRefreshToken, exists := c.Get("newRefreshToken"); exists {
					if token, ok := newRefreshToken.(string); ok {
						payload["refreshToken"] = token
						updated = true
					}
				}
				if refreshed, exists := c.Get("tokenRefreshed"); exists {
					if r, ok := refreshed.(bool); ok && r {
						payload["tokenRefreshed"] = true
						updated = true
					}
				}

				// 내용이 업데이트되었다면 다시 직렬화하여 응답으로 내보냄
				if updated {
					newBody, err := json.Marshal(payload)
					if err == nil {
						bw.Header().Set("Content-Length", strconv.Itoa(len(newBody)))
						bw.ResponseWriter.WriteHeader(bw.Status())
						bw.ResponseWriter.Write(newBody)
						return
					}
				}
			}
		}

		// 5. 토큰 주입이 필요 없거나 실패한 경우 원본 바디 그대로 응답
		bw.ResponseWriter.WriteHeader(bw.Status())
		bw.ResponseWriter.Write(responseBody)
	}
}
