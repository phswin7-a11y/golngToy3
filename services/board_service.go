package services

import (
	"errors"
	"golangToy3/models"
	"golangToy3/repositories"

	"gorm.io/gorm"
)

// BoardService 는 게시글 비즈니스 로직을 담당합니다
type BoardService interface {
	CreateBoard(userIdx int, req *models.BoardCreateRequest) (*models.BoardResponse, error)
	GetBoard(boardID int) (*models.BoardResponse, error)
	GetAllBoards(page, pageSize int) ([]models.BoardResponse, int64, error)
	GetBoardsByUserIdx(userIdx, page, pageSize int) ([]models.BoardResponse, int64, error)
	UpdateBoard(boardID, userIdx int, req *models.BoardUpdateRequest) (*models.BoardResponse, error)
	DeleteBoard(boardID, userIdx int) error
}

// boardService 는 BoardService를 구현합니다
type boardService struct {
	db        *gorm.DB
	boardRepo repositories.BoardRepository
	userRepo  repositories.UserRepository
}

// NewBoardService 는 BoardService 인스턴스를 생성합니다
func NewBoardService(db *gorm.DB, boardRepo repositories.BoardRepository, userRepo repositories.UserRepository) BoardService {
	return &boardService{db: db, boardRepo: boardRepo, userRepo: userRepo}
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
	// 트랜잭션 시작
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// 트랜잭션을 사용하는 리포지토리 복제본 생성
	userRepoTx := s.userRepo.WithTx(tx)
	boardRepoTx := s.boardRepo.WithTx(tx)

	// 사용자 조회
	user, err := userRepoTx.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, errors.New("사용자를 찾을 수 없습니다")
		}
		tx.Rollback()
		return nil, err
	}

	// 게시글 생성
	board := &models.Board{
		UserIdx: userIdx,
		Title:   req.Title,
		Content: req.Content,
	}

	// 게시글 저장
	if err := boardRepoTx.CreateBoard(board); err != nil {
		tx.Rollback()
		return nil, err
	}

	board.User = user

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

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

	responses := make([]models.BoardResponse, len(boards))
	for i, board := range boards {
		responses[i] = *s.convertToResponse(&board)
	}

	return responses, total, nil
}

// GetBoardsByUserIdx 는 특정 사용자의 게시글을 조회합니다
func (s *boardService) GetBoardsByUserIdx(userIdx, page, pageSize int) ([]models.BoardResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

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

	responses := make([]models.BoardResponse, len(boards))
	for i, board := range boards {
		responses[i] = *s.convertToResponse(&board)
	}

	return responses, total, nil
}

// UpdateBoard 는 게시글을 수정합니다
func (s *boardService) UpdateBoard(boardID, userIdx int, req *models.BoardUpdateRequest) (*models.BoardResponse, error) {
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	boardRepoTx := s.boardRepo.WithTx(tx)

	board, err := boardRepoTx.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, errors.New("게시글을 찾을 수 없습니다")
		}
		tx.Rollback()
		return nil, err
	}

	if board.UserIdx != userIdx {
		tx.Rollback()
		return nil, errors.New("수정 권한이 없습니다")
	}

	if req.Title != "" {
		board.Title = req.Title
	}
	if req.Content != "" {
		board.Content = req.Content
	}

	if err := boardRepoTx.UpdateBoard(boardID, board); err != nil {
		tx.Rollback()
		return nil, err
	}

	updatedBoard, err := boardRepoTx.GetBoardByID(boardID)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return s.convertToResponse(updatedBoard), nil
}

// DeleteBoard 는 게시글을 삭제합니다
func (s *boardService) DeleteBoard(boardID, userIdx int) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	boardRepoTx := s.boardRepo.WithTx(tx)

	board, err := boardRepoTx.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return errors.New("게시글을 찾을 수 없습니다")
		}
		tx.Rollback()
		return err
	}

	if board.UserIdx != userIdx {
		tx.Rollback()
		return errors.New("삭제 권한이 없습니다")
	}

	if err := boardRepoTx.DeleteBoard(boardID); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
