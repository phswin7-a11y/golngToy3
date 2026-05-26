package handlers

import (
	"golangToy3/models"
	"golangToy3/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CommentHandler 는 댓글 관련 API 핸들러입니다
type CommentHandler struct {
	commentService services.CommentService
}

// NewCommentHandler 는 CommentHandler 인스턴스를 생성합니다
func NewCommentHandler(commentService services.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

// CreateComment godoc
// @Summary 댓글 생성
// @Description 새로운 댓글을 생성합니다
// @Tags Comment
// @Accept json
// @Produce json
// @Param boardId path int true "게시글 ID"
// @Param userId path int true "작성자 IDX"
// @Param comment body models.CommentCreateRequest true "댓글 정보"
// @Success 201 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/boards/{boardId}/users/{userId}/comments [post]
func (h *CommentHandler) CreateComment(c *gin.Context) {
	boardID, err := strconv.Atoi(c.Param("boardId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 게시글 ID입니다"))
		return
	}

	userIdx, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 사용자 ID입니다"))
		return
	}

	var req models.CommentCreateRequest

	// 요청 바디 파싱
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다"))
		return
	}

	// 서비스 호출
	comment, err := h.commentService.CreateComment(boardID, userIdx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("댓글이 생성되었습니다", comment))
}

// GetComment godoc
// @Summary 댓글 조회
// @Description 특정 댓글을 조회합니다
// @Tags Comment
// @Accept json
// @Produce json
// @Param commentId path int true "댓글 ID"
// @Success 200 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/comments/{commentId} [get]
func (h *CommentHandler) GetComment(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 댓글 ID입니다"))
		return
	}

	// 서비스 호출
	comment, err := h.commentService.GetComment(commentID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("댓글을 조회했습니다", comment))
}

// GetCommentsByBoardID godoc
// @Summary 게시글의 댓글 조회
// @Description 특정 게시글의 댓글을 페이지네이션과 함께 조회합니다
// @Tags Comment
// @Accept json
// @Produce json
// @Param boardId path int true "게시글 ID"
// @Param page query int false "페이지 번호" default(1)
// @Param pageSize query int false "페이지 크기" default(10)
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/boards/{boardId}/comments [get]
func (h *CommentHandler) GetCommentsByBoardID(c *gin.Context) {
	boardID, err := strconv.Atoi(c.Param("boardId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 게시글 ID입니다"))
		return
	}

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
	comments, total, err := h.commentService.GetCommentsByBoardID(boardID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponseWithPagination("게시글 댓글 목록을 조회했습니다", comments, page, pageSize, total))
}

// GetCommentsByUserIdx godoc
// @Summary 사용자의 댓글 조회
// @Description 특정 사용자의 댓글을 페이지네이션과 함께 조회합니다
// @Tags Comment
// @Accept json
// @Produce json
// @Param userId path int true "작성자 IDX"
// @Param page query int false "페이지 번호" default(1)
// @Param pageSize query int false "페이지 크기" default(10)
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/users/{userId}/comments [get]
func (h *CommentHandler) GetCommentsByUserIdx(c *gin.Context) {
	userIdx, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 사용자 ID입니다"))
		return
	}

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
	comments, total, err := h.commentService.GetCommentsByUserIdx(userIdx, page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponseWithPagination("사용자 댓글 목록을 조회했습니다", comments, page, pageSize, total))
}

// UpdateComment godoc
// @Summary 댓글 수정
// @Description 댓글을 수정합니다
// @Tags Comment
// @Accept json
// @Produce json
// @Param commentId path int true "댓글 ID"
// @Param userId path int true "작성자 IDX"
// @Param comment body models.CommentUpdateRequest true "수정할 댓글 정보"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/comments/{commentId}/users/{userId} [put]
func (h *CommentHandler) UpdateComment(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 댓글 ID입니다"))
		return
	}

	userIdx, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 사용자 ID입니다"))
		return
	}

	var req models.CommentUpdateRequest

	// 요청 바디 파싱
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다"))
		return
	}

	// 서비스 호출
	comment, err := h.commentService.UpdateComment(commentID, userIdx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("댓글이 수정되었습니다", comment))
}

// DeleteComment godoc
// @Summary 댓글 삭제
// @Description 댓글을 삭제합니다
// @Tags Comment
// @Accept json
// @Produce json
// @Param commentId path int true "댓글 ID"
// @Param userId path int true "작성자 IDX"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/comments/{commentId}/users/{userId} [delete]
func (h *CommentHandler) DeleteComment(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 댓글 ID입니다"))
		return
	}

	userIdx, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 사용자 ID입니다"))
		return
	}

	// 서비스 호출
	err = h.commentService.DeleteComment(commentID, userIdx)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("댓글이 삭제되었습니다", nil))
}
