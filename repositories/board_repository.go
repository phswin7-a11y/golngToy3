package repositories

import (
	"golangToy3/models"

	"gorm.io/gorm"
)

// BoardRepository 는 게시글 데이터 접근 계층입니다
type BoardRepository interface {
	// CreateBoard 는 새로운 게시글을 생성합니다
	CreateBoard(board *models.Board) error

	// GetBoardByID 는 게시글 ID로 게시글을 조회합니다
	GetBoardByID(boardID int) (*models.Board, error)

	// GetAllBoards 는 모든 게시글을 페이지네이션과 함께 조회합니다
	GetAllBoards(page, pageSize int) ([]models.Board, int64, error)

	// GetBoardsByUserIdx 는 특정 사용자의 게시글을 조회합니다
	GetBoardsByUserIdx(userIdx, page, pageSize int) ([]models.Board, int64, error)

	// UpdateBoard 는 게시글을 수정합니다
	UpdateBoard(boardID int, board *models.Board) error

	// DeleteBoard 는 게시글을 삭제합니다
	DeleteBoard(boardID int) error

	// WithTx 는 트랜잭션을 사용하는 복제 리포지토리를 반환합니다
	WithTx(tx *gorm.DB) BoardRepository
}

// boardRepository 는 BoardRepository를 구현합니다
type boardRepository struct {
	db *gorm.DB
}

// NewBoardRepository 는 BoardRepository 인스턴스를 생성합니다
func NewBoardRepository(db *gorm.DB) BoardRepository {
	return &boardRepository{db: db}
}

// WithTx 는 트랜잭션을 사용하는 BoardRepository 복제본을 반환합니다
func (r *boardRepository) WithTx(tx *gorm.DB) BoardRepository {
	return &boardRepository{db: tx}
}

// CreateBoard 는 새로운 게시글을 생성합니다
func (r *boardRepository) CreateBoard(board *models.Board) error {
	return r.db.Create(board).Error
}

// GetBoardByID 는 게시글 ID로 게시글을 조회합니다
func (r *boardRepository) GetBoardByID(boardID int) (*models.Board, error) {
	var board models.Board
	err := r.db.Preload("User").Where("board_id = ?", boardID).First(&board).Error
	if err != nil {
		return nil, err
	}
	return &board, nil
}

// GetAllBoards 는 모든 게시글을 페이지네이션과 함께 조회합니다
func (r *boardRepository) GetAllBoards(page, pageSize int) ([]models.Board, int64, error) {
	var boards []models.Board
	var total int64

	if err := r.db.Model(&models.Board{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := r.db.Preload("User").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&boards).Error
	if err != nil {
		return nil, 0, err
	}

	return boards, total, nil
}

// GetBoardsByUserIdx 는 특정 사용자의 게시글을 조회합니다
func (r *boardRepository) GetBoardsByUserIdx(userIdx, page, pageSize int) ([]models.Board, int64, error) {
	var boards []models.Board
	var total int64

	if err := r.db.Model(&models.Board{}).Where("user_idx = ?", userIdx).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := r.db.Where("user_idx = ?", userIdx).Preload("User").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&boards).Error
	if err != nil {
		return nil, 0, err
	}

	return boards, total, nil
}

// UpdateBoard 는 게시글을 수정합니다
func (r *boardRepository) UpdateBoard(boardID int, board *models.Board) error {
	return r.db.Where("board_id = ?", boardID).Updates(board).Error
}

// DeleteBoard 는 게시글을 삭제합니다
func (r *boardRepository) DeleteBoard(boardID int) error {
	return r.db.Where("board_id = ?", boardID).Delete(&models.Board{}).Error
}
