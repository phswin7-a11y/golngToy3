package handlers

import (
	"golangToy3/models"
	"golangToy3/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthHandler 는 인증 관련 API 핸들러입니다
type AuthHandler struct {
	authService services.AuthService
}

// NewAuthHandler 는 AuthHandler 인스턴스를 생성합니다
func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register godoc
// @Summary 회원가입
// @Description 새로운 사용자를 등록합니다
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body models.UserCreateRequest true "회원가입 정보"
// @Success 201 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다: "+err.Error()))
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("회원가입에 성공했습니다", user))
}

// Login godoc
// @Summary 로그인
// @Description 사용자 로그인 후 액세스 토큰과 리프레시 토큰을 발급합니다
// @Tags Auth
// @Accept json
// @Produce json
// @Param credentials body models.UserLoginRequest true "로그인 정보"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다"))
		return
	}

	tokens, err := h.authService.Login(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("로그인에 성공했습니다", tokens))
}

// RefreshToken godoc
// @Summary 토큰 갱신
// @Description 리프레시 토큰으로 새로운 액세스/리프레시 토큰을 발급합니다
// @Tags Auth
// @Accept json
// @Produce json
// @Param refresh body models.RefreshTokenRequest true "리프레시 토큰"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req models.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다"))
		return
	}

	tokens, err := h.authService.RefreshToken(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("토큰이 갱신되었습니다", tokens))
}
