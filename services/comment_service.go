package services

import (
	"errors"
	"golangToy3/models"
	"golangToy3/repositories"

	"gorm.io/gorm"
)

// CommentService 는 댓글 비즈니스 로직을 담당합니다
type CommentService interface {
	CreateComment(boardID, userIdx int, req *models.CommentCreateRequest) (*models.CommentResponse, error)
	GetComment(commentID int) (*models.CommentResponse, error)
	GetCommentsByBoardID(boardID, page, pageSize int) ([]models.CommentResponse, int64, error)
	GetCommentsByUserIdx(userIdx, page, pageSize int) ([]models.CommentResponse, int64, error)
	UpdateComment(commentID, userIdx int, req *models.CommentUpdateRequest) (*models.CommentResponse, error)
	DeleteComment(commentID, userIdx int) error
}

// commentService 는 CommentService를 구현합니다
type commentService struct {
	db          *gorm.DB
	commentRepo repositories.CommentRepository
	boardRepo   repositories.BoardRepository
	userRepo    repositories.UserRepository
}

// NewCommentService 는 CommentService 인스턴스를 생성합니다
func NewCommentService(
	db *gorm.DB,
	commentRepo repositories.CommentRepository,
	boardRepo repositories.BoardRepository,
	userRepo repositories.UserRepository,
) CommentService {
	return &commentService{
		db:          db,
		commentRepo: commentRepo,
		boardRepo:   boardRepo,
		userRepo:    userRepo,
	}
}

// convertToResponse 는 Comment를 CommentResponse로 변환합니다
func (s *commentService) convertToResponse(comment *models.Comment) *models.CommentResponse {
	response := &models.CommentResponse{
		ID:        comment.CommentID,
		BoardID:   comment.BoardID,
		UserIdx:   comment.UserIdx,
		Content:   comment.Content,
		MadeAt:    comment.MadeAt,
		UpdatedAt: comment.UpdatedAt,
		Step:      comment.Step,
	}

	if comment.User != nil {
		response.Author = &models.UserResponse{
			UserIdx:   comment.User.UserIdx,
			UserID:    comment.User.UserID,
			Username:  comment.User.Username,
			Email:     comment.User.Email,
			CreatedAt: comment.User.CreatedAt,
			LastLogin: comment.User.LastLogin,
		}
	}

	return response
}

// CreateComment 는 새로운 댓글을 생성합니다
func (s *commentService) CreateComment(boardID, userIdx int, req *models.CommentCreateRequest) (*models.CommentResponse, error) {
	// 트랜잭션 시작
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// 트랜잭션을 사용하는 리포지토리 복제본 생성
	commentRepoTx := s.commentRepo.WithTx(tx)
	boardRepoTx := s.boardRepo.WithTx(tx)
	userRepoTx := s.userRepo.WithTx(tx)

	// 게시글 조회
	board, err := boardRepoTx.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, errors.New("게시글을 찾을 수 없습니다")
		}
		tx.Rollback()
		return nil, err
	}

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

	// 댓글 생성
	comment := &models.Comment{
		BoardID: boardID,
		UserIdx: userIdx,
		Content: req.Content,
		Step:    req.Step,
	}

	// 댓글 저장
	if err := commentRepoTx.CreateComment(comment); err != nil {
		tx.Rollback()
		return nil, err
	}

	comment.Board = board
	comment.User = user

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return s.convertToResponse(comment), nil
}

// GetComment 는 댓글을 조회합니다
func (s *commentService) GetComment(commentID int) (*models.CommentResponse, error) {
	comment, err := s.commentRepo.GetCommentByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("댓글을 찾을 수 없습니다")
		}
		return nil, err
	}

	return s.convertToResponse(comment), nil
}

// GetCommentsByBoardID 는 게시글의 댓글을 조회합니다
func (s *commentService) GetCommentsByBoardID(boardID, page, pageSize int) ([]models.CommentResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	_, err := s.boardRepo.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, errors.New("게시글을 찾을 수 없습니다")
		}
		return nil, 0, err
	}

	// 댓글 조회
	comments, total, err := s.commentRepo.GetCommentsByBoardID(boardID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// 댓글을 응답 형식으로 변환
	responses := make([]models.CommentResponse, len(comments))
	for i, comment := range comments {
		// 댓글 작성자 정보 조회
		responses[i] = *s.convertToResponse(&comment)
	}

	return responses, total, nil
}

// GetCommentsByUserIdx 는 사용자의 댓글을 조회합니다
func (s *commentService) GetCommentsByUserIdx(userIdx, page, pageSize int) ([]models.CommentResponse, int64, error) {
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

	comments, total, err := s.commentRepo.GetCommentsByUserIdx(userIdx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]models.CommentResponse, len(comments))
	for i, comment := range comments {
		responses[i] = *s.convertToResponse(&comment)
	}

	return responses, total, nil
}

// UpdateComment 는 댓글을 수정합니다
func (s *commentService) UpdateComment(commentID, userIdx int, req *models.CommentUpdateRequest) (*models.CommentResponse, error) {
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	commentRepoTx := s.commentRepo.WithTx(tx)

	comment, err := commentRepoTx.GetCommentByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, errors.New("댓글을 찾을 수 없습니다")
		}
		tx.Rollback()
		return nil, err
	}

	if comment.UserIdx != userIdx {
		tx.Rollback()
		return nil, errors.New("수정 권한이 없습니다")
	}

	comment.Content = req.Content

	if err := commentRepoTx.UpdateComment(commentID, comment); err != nil {
		tx.Rollback()
		return nil, err
	}

	updatedComment, err := commentRepoTx.GetCommentByID(commentID)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return s.convertToResponse(updatedComment), nil
}

// DeleteComment 는 댓글을 삭제합니다
func (s *commentService) DeleteComment(commentID, userIdx int) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	commentRepoTx := s.commentRepo.WithTx(tx)

	comment, err := commentRepoTx.GetCommentByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return errors.New("댓글을 찾을 수 없습니다")
		}
		tx.Rollback()
		return err
	}

	if comment.UserIdx != userIdx {
		tx.Rollback()
		return errors.New("삭제 권한이 없습니다")
	}

	if err := commentRepoTx.DeleteComment(commentID); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
