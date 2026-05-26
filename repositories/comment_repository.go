package repositories

import (
	"golangToy3/models"

	"gorm.io/gorm"
)

// CommentRepository 는 댓글 데이터 접근 계층입니다
type CommentRepository interface {
	// CreateComment 는 새로운 댓글을 생성합니다
	CreateComment(comment *models.Comment) error

	// GetCommentByID 는 댓글 ID로 댓글을 조회합니다
	GetCommentByID(commentID int) (*models.Comment, error)

	// GetCommentsByBoardID 는 게시글의 모든 댓글을 페이지네이션과 함께 조회합니다
	GetCommentsByBoardID(boardID, page, pageSize int) ([]models.Comment, int64, error)

	// GetCommentsByUserIdx 는 특정 사용자의 댓글을 조회합니다
	GetCommentsByUserIdx(userIdx, page, pageSize int) ([]models.Comment, int64, error)

	// UpdateComment 는 댓글을 수정합니다
	UpdateComment(commentID int, comment *models.Comment) error

	// DeleteComment 는 댓글을 삭제합니다
	DeleteComment(commentID int) error

	// WithTx 는 트랜잭션을 사용하는 복제 리포지토리를 반환합니다
	WithTx(tx *gorm.DB) CommentRepository
}

// commentRepository 는 CommentRepository를 구현합니다
type commentRepository struct {
	db *gorm.DB
}

// NewCommentRepository 는 CommentRepository 인스턴스를 생성합니다
func NewCommentRepository(db *gorm.DB) CommentRepository {
	return &commentRepository{db: db}
}

// WithTx 는 트랜잭션을 사용하는 CommentRepository 복제본을 반환합니다
func (r *commentRepository) WithTx(tx *gorm.DB) CommentRepository {
	return &commentRepository{db: tx}
}

// CreateComment 는 새로운 댓글을 생성합니다
func (r *commentRepository) CreateComment(comment *models.Comment) error {
	return r.db.Create(comment).Error
}

// GetCommentByID 는 댓글 ID로 댓글을 조회합니다
func (r *commentRepository) GetCommentByID(commentID int) (*models.Comment, error) {
	var comment models.Comment
	err := r.db.Preload("User").Preload("Board").Where("comment_id = ?", commentID).First(&comment).Error
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// GetCommentsByBoardID 는 게시글의 모든 댓글을 페이지네이션과 함께 조회합니다
func (r *commentRepository) GetCommentsByBoardID(boardID, page, pageSize int) ([]models.Comment, int64, error) {
	var comments []models.Comment
	var total int64

	if err := r.db.Model(&models.Comment{}).Where("board_id = ?", boardID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := r.db.Where("board_id = ?", boardID).Preload("User").Offset(offset).Limit(pageSize).Order("made_at ASC").Find(&comments).Error
	if err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// GetCommentsByUserIdx 는 특정 사용자의 댓글을 조회합니다
func (r *commentRepository) GetCommentsByUserIdx(userIdx, page, pageSize int) ([]models.Comment, int64, error) {
	var comments []models.Comment
	var total int64

	if err := r.db.Model(&models.Comment{}).Where("user_idx = ?", userIdx).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := r.db.Where("user_idx = ?", userIdx).Preload("User").Offset(offset).Limit(pageSize).Order("made_at DESC").Find(&comments).Error
	if err != nil {
		return nil, 0, err
	}

	return comments, total, nil
}

// UpdateComment 는 댓글을 수정합니다
func (r *commentRepository) UpdateComment(commentID int, comment *models.Comment) error {
	return r.db.Where("comment_id = ?", commentID).Updates(comment).Error
}

// DeleteComment 는 댓글을 삭제합니다
func (r *commentRepository) DeleteComment(commentID int) error {
	return r.db.Where("comment_id = ?", commentID).Delete(&models.Comment{}).Error
}
