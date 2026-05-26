package services

import (
	"errors"
	"golangToy3/models"
	"golangToy3/repositories"

	"gorm.io/gorm"
)

// boardService 는 BoardService를 구현합니다
type boardService struct {
	boardRepo repositories.BoardRepository
	userRepo  repositories.UserRepository
}

// NewBoardService 는 BoardService 인스턴스를 생성합니다
func NewBoardService(boardRepo repositories.BoardRepository, userRepo repositories.UserRepository) BoardService {
	return &boardService{
		boardRepo: boardRepo,
		userRepo:  userRepo,
	}
}

// convertToResponse 는 Board를 BoardResponse로 변환합니다
func (s *boardService) convertToResponse(board *models.Board) *models.BoardResponse {
	response := &models.BoardResponse{
		ID:        board.BoardID,
		UserIdx:   board.UserIdx,
		Title:     board.Title,
		Content:   board.Content,
		CreatedAt: board.CreatedAt,
		UpdatedAt: board.UpdatedAt,
	}

	// 사용자 정보 추가
	if board.User != nil {
		response.Author = &models.UserResponse{
			UserIdx:   board.User.UserIdx,
			UserID:    board.User.UserID,
			Username:  board.User.Username,
			Email:     board.User.Email,
			CreatedAt: board.User.CreatedAt,
			LastLogin: board.User.LastLogin,
		}
	}

	return response
}

// CreateBoard 는 새로운 게시글을 생성합니다
func (s *boardService) CreateBoard(userIdx int, req *models.BoardCreateRequest) (*models.BoardResponse, error) {
	// 사용자 존재 확인
	user, err := s.userRepo.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("사용자를 찾을 수 없습니다")
		}
		return nil, err
	}

	// 게시글 생성
	board := &models.Board{
		UserIdx: userIdx,
		Title:   req.Title,
		Content: req.Content,
	}

	if err := s.boardRepo.CreateBoard(board); err != nil {
		return nil, err
	}

	// 생성된 게시글에 사용자 정보 추가
	board.User = user

	return s.convertToResponse(board), nil
}

// GetBoard 는 게시글을 조회합니다
func (s *boardService) GetBoard(boardID int) (*models.BoardResponse, error) {
	board, err := s.boardRepo.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("게시글을 찾을 수 없습니다")
		}
		return nil, err
	}

	return s.convertToResponse(board), nil
}

// GetAllBoards 는 모든 게시글을 조회합니다
func (s *boardService) GetAllBoards(page, pageSize int) ([]models.BoardResponse, int64, error) {
	// 기본값 설정
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	boards, total, err := s.boardRepo.GetAllBoards(page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// Board 배열을 BoardResponse 배열로 변환
	responses := make([]models.BoardResponse, len(boards))
	for i, board := range boards {
		responses[i] = *s.convertToResponse(&board)
	}

	return responses, total, nil
}

// GetBoardsByUserIdx 는 특정 사용자의 게시글을 조회합니다
func (s *boardService) GetBoardsByUserIdx(userIdx, page, pageSize int) ([]models.BoardResponse, int64, error) {
	// 기본값 설정
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 사용자 존재 확인
	_, err := s.userRepo.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, errors.New("사용자를 찾을 수 없습니다")
		}
		return nil, 0, err
	}

	boards, total, err := s.boardRepo.GetBoardsByUserIdx(userIdx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// Board 배열을 BoardResponse 배열로 변환
	responses := make([]models.BoardResponse, len(boards))
	for i, board := range boards {
		responses[i] = *s.convertToResponse(&board)
	}

	return responses, total, nil
}

// UpdateBoard 는 게시글을 수정합니다
func (s *boardService) UpdateBoard(boardID, userIdx int, req *models.BoardUpdateRequest) (*models.BoardResponse, error) {
	// 게시글 조회
	board, err := s.boardRepo.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("게시글을 찾을 수 없습니다")
		}
		return nil, err
	}

	// 작성자 확인
	if board.UserIdx != userIdx {
		return nil, errors.New("수정 권한이 없습니다")
	}

	// 수정할 필드만 업데이트
	if req.Title != "" {
		board.Title = req.Title
	}
	if req.Content != "" {
		board.Content = req.Content
	}

	// 업데이트
	if err := s.boardRepo.UpdateBoard(boardID, board); err != nil {
		return nil, err
	}

	// 최종 정보 조회
	updatedBoard, _ := s.boardRepo.GetBoardByID(boardID)
	return s.convertToResponse(updatedBoard), nil
}

// DeleteBoard 는 게시글을 삭제합니다
func (s *boardService) DeleteBoard(boardID, userIdx int) error {
	// 게시글 조회
	board, err := s.boardRepo.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("게시글을 찾을 수 없습니다")
		}
		return err
	}

	// 작성자 확인
	if board.UserIdx != userIdx {
		return errors.New("삭제 권한이 없습니다")
	}

	return s.boardRepo.DeleteBoard(boardID)
}
