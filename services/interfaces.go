package services

import "golangToy3/models"

// UserService 는 사용자 비즈니스 로직을 담당합니다
type UserService interface {
	// CreateUser 는 새로운 사용자를 생성합니다
	CreateUser(req *models.UserCreateRequest) (*models.UserResponse, error)

	// GetUser 는 사용자를 조회합니다
	GetUser(userIdx int) (*models.UserResponse, error)

	// GetAllUsers 는 모든 사용자를 조회합니다
	GetAllUsers(page, pageSize int) ([]models.UserResponse, int64, error)

	// UpdateUser 는 사용자 정보를 수정합니다
	UpdateUser(userIdx int, req *models.UserUpdateRequest) (*models.UserResponse, error)

	// DeleteUser 는 사용자를 삭제합니다
	DeleteUser(userIdx int) error
}

// BoardService 는 게시글 비즈니스 로직을 담당합니다
type BoardService interface {
	// CreateBoard 는 새로운 게시글을 생성합니다
	CreateBoard(userIdx int, req *models.BoardCreateRequest) (*models.BoardResponse, error)

	// GetBoard 는 게시글을 조회합니다
	GetBoard(boardID int) (*models.BoardResponse, error)

	// GetAllBoards 는 모든 게시글을 조회합니다
	GetAllBoards(page, pageSize int) ([]models.BoardResponse, int64, error)

	// GetBoardsByUserIdx 는 특정 사용자의 게시글을 조회합니다
	GetBoardsByUserIdx(userIdx, page, pageSize int) ([]models.BoardResponse, int64, error)

	// UpdateBoard 는 게시글을 수정합니다
	UpdateBoard(boardID, userIdx int, req *models.BoardUpdateRequest) (*models.BoardResponse, error)

	// DeleteBoard 는 게시글을 삭제합니다
	DeleteBoard(boardID, userIdx int) error
}

// CommentService 는 댓글 비즈니스 로직을 담당합니다
type CommentService interface {
	// CreateComment 는 새로운 댓글을 생성합니다
	CreateComment(boardID, userIdx int, req *models.CommentCreateRequest) (*models.CommentResponse, error)

	// GetComment 는 댓글을 조회합니다
	GetComment(commentID int) (*models.CommentResponse, error)

	// GetCommentsByBoardID 는 게시글의 댓글을 조회합니다
	GetCommentsByBoardID(boardID, page, pageSize int) ([]models.CommentResponse, int64, error)

	// GetCommentsByUserIdx 는 사용자의 댓글을 조회합니다
	GetCommentsByUserIdx(userIdx, page, pageSize int) ([]models.CommentResponse, int64, error)

	// UpdateComment 는 댓글을 수정합니다
	UpdateComment(commentID, userIdx int, req *models.CommentUpdateRequest) (*models.CommentResponse, error)

	// DeleteComment 는 댓글을 삭제합니다
	DeleteComment(commentID, userIdx int) error
}
