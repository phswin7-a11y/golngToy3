package services

import (
	"errors"
	"golangToy3/models"
	"golangToy3/repositories"

	"gorm.io/gorm"
)

// commentService 는 CommentService를 구현합니다
type commentService struct {
	commentRepo repositories.CommentRepository
	boardRepo   repositories.BoardRepository
	userRepo    repositories.UserRepository
}

// NewCommentService 는 CommentService 인스턴스를 생성합니다
func NewCommentService(
	commentRepo repositories.CommentRepository,
	boardRepo repositories.BoardRepository,
	userRepo repositories.UserRepository,
) CommentService {
	return &commentService{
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

	// 사용자 정보 추가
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
	// 게시글 존재 확인
	board, err := s.boardRepo.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("게시글을 찾을 수 없습니다")
		}
		return nil, err
	}

	// 사용자 존재 확인
	user, err := s.userRepo.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("사용자를 찾을 수 없습니다")
		}
		return nil, err
	}

	// 댓글 생성
	comment := &models.Comment{
		BoardID: boardID,
		UserIdx: userIdx,
		Content: req.Content,
		Step:    req.Step,
	}

	if err := s.commentRepo.CreateComment(comment); err != nil {
		return nil, err
	}

	// 생성된 댓글에 관계 정보 추가
	comment.Board = board
	comment.User = user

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
	// 기본값 설정
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 게시글 존재 확인
	_, err := s.boardRepo.GetBoardByID(boardID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, errors.New("게시글을 찾을 수 없습니다")
		}
		return nil, 0, err
	}

	comments, total, err := s.commentRepo.GetCommentsByBoardID(boardID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// Comment 배열을 CommentResponse 배열로 변환
	responses := make([]models.CommentResponse, len(comments))
	for i, comment := range comments {
		responses[i] = *s.convertToResponse(&comment)
	}

	return responses, total, nil
}

// GetCommentsByUserIdx 는 사용자의 댓글을 조회합니다
func (s *commentService) GetCommentsByUserIdx(userIdx, page, pageSize int) ([]models.CommentResponse, int64, error) {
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

	comments, total, err := s.commentRepo.GetCommentsByUserIdx(userIdx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// Comment 배열을 CommentResponse 배열로 변환
	responses := make([]models.CommentResponse, len(comments))
	for i, comment := range comments {
		responses[i] = *s.convertToResponse(&comment)
	}

	return responses, total, nil
}

// UpdateComment 는 댓글을 수정합니다
func (s *commentService) UpdateComment(commentID, userIdx int, req *models.CommentUpdateRequest) (*models.CommentResponse, error) {
	// 댓글 조회
	comment, err := s.commentRepo.GetCommentByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("댓글을 찾을 수 없습니다")
		}
		return nil, err
	}

	// 작성자 확인
	if comment.UserIdx != userIdx {
		return nil, errors.New("수정 권한이 없습니다")
	}

	// 내용 수정
	comment.Content = req.Content

	// 업데이트
	if err := s.commentRepo.UpdateComment(commentID, comment); err != nil {
		return nil, err
	}

	// 최종 정보 조회
	updatedComment, _ := s.commentRepo.GetCommentByID(commentID)
	return s.convertToResponse(updatedComment), nil
}

// DeleteComment 는 댓글을 삭제합니다
func (s *commentService) DeleteComment(commentID, userIdx int) error {
	// 댓글 조회
	comment, err := s.commentRepo.GetCommentByID(commentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("댓글을 찾을 수 없습니다")
		}
		return err
	}

	// 작성자 확인
	if comment.UserIdx != userIdx {
		return errors.New("삭제 권한이 없습니다")
	}

	return s.commentRepo.DeleteComment(commentID)
}
