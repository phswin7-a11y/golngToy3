package handlers

import (
	"golangToy3/models"
	"golangToy3/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserHandler 는 사용자 관련 API 핸들러입니다
type UserHandler struct {
	userService services.UserService
}

// NewUserHandler 는 UserHandler 인스턴스를 생성합니다
func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUser godoc
// @Summary 사용자 생성
// @Description 새로운 사용자를 생성합니다
// @Tags User
// @Accept json
// @Produce json
// @Param user body models.UserCreateRequest true "사용자 정보"
// @Success 201 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req models.UserCreateRequest

	// 요청 바디 파싱
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다"))
		return
	}

	// 서비스 호출
	user, err := h.userService.CreateUser(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("사용자가 생성되었습니다", user))
}

// GetUser godoc
// @Summary 사용자 조회
// @Description 특정 사용자 정보를 조회합니다
// @Tags User
// @Accept json
// @Produce json
// @Param userId path int true "사용자 IDX"
// @Success 200 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/users/{userId} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	userIdx, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 사용자 ID입니다"))
		return
	}

	// 서비스 호출
	user, err := h.userService.GetUser(userIdx)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("사용자 정보를 조회했습니다", user))
}

// GetAllUsers godoc
// @Summary 모든 사용자 조회
// @Description 모든 사용자를 페이지네이션과 함께 조회합니다
// @Tags User
// @Accept json
// @Produce json
// @Param page query int false "페이지 번호" default(1)
// @Param pageSize query int false "페이지 크기" default(10)
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/users [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	page := 1
	pageSize := 10

	// 쿼리 파라미터 파싱
	if p := c.Query("page"); p != "" {
		if pageNum, err := strconv.Atoi(p); err == nil && pageNum > 0 {
			page = pageNum
		}
	}

	if ps := c.Query("pageSize"); ps != "" {
		if pageNum, err := strconv.Atoi(ps); err == nil && pageNum > 0 && pageNum <= 100 {
			pageSize = pageNum
		}
	}

	// 서비스 호출
	users, total, err := h.userService.GetAllUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponseWithPagination("사용자 목록을 조회했습니다", users, page, pageSize, total))
}

// UpdateUser godoc
// @Summary 사용자 수정
// @Description 사용자 정보를 수정합니다
// @Tags User
// @Accept json
// @Produce json
// @Param userId path int true "사용자 IDX"
// @Param user body models.UserUpdateRequest true "수정할 사용자 정보"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/users/{userId} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	userIdx, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 사용자 ID입니다"))
		return
	}

	var req models.UserUpdateRequest

	// 요청 바디 파싱
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다"))
		return
	}

	// 서비스 호출
	user, err := h.userService.UpdateUser(userIdx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("사용자 정보가 수정되었습니다", user))
}

// DeleteUser godoc
// @Summary 사용자 삭제
// @Description 사용자를 삭제합니다
// @Tags User
// @Accept json
// @Produce json
// @Param userId path int true "사용자 IDX"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/users/{userId} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	userIdx, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 사용자 ID입니다"))
		return
	}

	// 서비스 호출
	err = h.userService.DeleteUser(userIdx)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("사용자가 삭제되었습니다", nil))
}
