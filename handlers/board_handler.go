package handlers

import (
	"golangToy3/models"
	"golangToy3/services"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// BoardHandler 는 게시글 관련 API 핸들러입니다
type BoardHandler struct {
	boardService services.BoardService
}

// NewBoardHandler 는 BoardHandler 인스턴스를 생성합니다
func NewBoardHandler(boardService services.BoardService) *BoardHandler {
	return &BoardHandler{
		boardService: boardService,
	}
}

// CreateBoard godoc
// @Summary 게시글 생성
// @Description 새로운 게시글을 생성합니다
// @Tags Board
// @Accept json
// @Produce json
// @Param userId path int true "작성자 IDX"
// @Param board body models.BoardCreateRequest true "게시글 정보"
// @Success 201 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/users/{userId}/boards [post]
func (h *BoardHandler) CreateBoard(c *gin.Context) {
	userIdx, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 사용자 ID입니다"))
		return
	}

	var req models.BoardCreateRequest

	// 요청 바디 파싱
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다"))
		return
	}

	// 서비스 호출
	board, err := h.boardService.CreateBoard(userIdx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("게시글이 생성되었습니다", board))
}

// GetBoard godoc
// @Summary 게시글 조회
// @Description 특정 게시글을 조회합니다
// @Tags Board
// @Accept json
// @Produce json
// @Param boardId path int true "게시글 ID"
// @Success 200 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/boards/{boardId} [get]
func (h *BoardHandler) GetBoard(c *gin.Context) {
	boardID, err := strconv.Atoi(c.Param("boardId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("잘못된 게시글 ID입니다"))
		return
	}

	// 서비스 호출
	board, err := h.boardService.GetBoard(boardID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("게시글을 조회했습니다", board))
}

// GetAllBoards godoc
// @Summary 모든 게시글 조회
// @Description 모든 게시글을 페이지네이션과 함께 조회합니다
// @Tags Board
// @Accept json
// @Produce json
// @Param page query int false "페이지 번호" default(1)
// @Param pageSize query int false "페이지 크기" default(10)
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/boards [get]
func (h *BoardHandler) GetAllBoards(c *gin.Context) {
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
	boards, total, err := h.boardService.GetAllBoards(page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}
	logger := slog.Default()
	logger.Info("모든 게시글 조회",
		"path", c.Request.URL.Path,
		"method", c.Request.Method,
		"page", page,
		"pageSize", pageSize,
		"total", total,
		"boardsReturned", len(boards),
	)
	c.JSON(http.StatusOK, models.NewSuccessResponseWithPagination("게시글 목록을 조회했습니다", boards, page, pageSize, total))
}

// GetBoardsByUserIdx godoc
// @Summary 사용자의 게시글 조회
// @Description 특정 사용자의 게시글을 페이지네이션과 함께 조회합니다
// @Tags Board
// @Accept json
// @Produce json
// @Param userId path int true "작성자 IDX"
// @Param page query int false "페이지 번호" default(1)
// @Param pageSize query int false "페이지 크기" default(10)
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Router /api/users/{userId}/boards [get]
func (h *BoardHandler) GetBoardsByUserIdx(c *gin.Context) {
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
	boards, total, err := h.boardService.GetBoardsByUserIdx(userIdx, page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponseWithPagination("사용자 게시글 목록을 조회했습니다", boards, page, pageSize, total))
}

// UpdateBoard godoc
// @Summary 게시글 수정
// @Description 게시글을 수정합니다
// @Tags Board
// @Accept json
// @Produce json
// @Param boardId path int true "게시글 ID"
// @Param userId path int true "작성자 IDX"
// @Param board body models.BoardUpdateRequest true "수정할 게시글 정보"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/boards/{boardId}/users/{userId} [put]
func (h *BoardHandler) UpdateBoard(c *gin.Context) {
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

	var req models.BoardUpdateRequest

	// 요청 바디 파싱
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("요청 형식이 올바르지 않습니다"))
		return
	}

	// 서비스 호출
	board, err := h.boardService.UpdateBoard(boardID, userIdx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("게시글이 수정되었습니다", board))
}

// DeleteBoard godoc
// @Summary 게시글 삭제
// @Description 게시글을 삭제합니다
// @Tags Board
// @Accept json
// @Produce json
// @Param boardId path int true "게시글 ID"
// @Param userId path int true "작성자 IDX"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} models.ApiResponse
// @Failure 404 {object} models.ApiResponse
// @Router /api/boards/{boardId}/users/{userId} [delete]
func (h *BoardHandler) DeleteBoard(c *gin.Context) {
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

	// 서비스 호출
	err = h.boardService.DeleteBoard(boardID, userIdx)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("게시글이 삭제되었습니다", nil))
}
