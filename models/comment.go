package models

import "time"

// Comment 는 댓글 정보를 나타내는 모델입니다
type Comment struct {
	CommentID int       `gorm:"column:comment_id;primaryKey" json:"id"`
	BoardID   int       `gorm:"column:board_id" json:"boardId" binding:"required"`
	UserIdx   int       `gorm:"column:user_idx" json:"userId" binding:"required"`
	Content   string    `gorm:"column:content" json:"content" binding:"required"`
	MadeAt    time.Time `gorm:"column:made_at;autoCreateTime:milli" json:"madeAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime:milli" json:"updatedAt"`
	Step      int       `gorm:"column:step;default:0" json:"step"`

	// 관계 설정
	Board *Board `gorm:"foreignKey:BoardID;references:BoardID" json:"board,omitempty"`
	User  *User  `gorm:"foreignKey:UserIdx;references:UserIdx" json:"author,omitempty"`
}

// TableName 은 테이블 이름을 명시합니다
func (Comment) TableName() string {
	return "t_comment"
}

// CommentResponse 는 API 응답용 댓글 정보입니다
type CommentResponse struct {
	ID        int           `json:"id"`
	BoardID   int           `json:"boardId"`
	UserIdx   int           `json:"userId"`
	Content   string        `json:"content"`
	MadeAt    time.Time     `json:"madeAt"`
	UpdatedAt time.Time     `json:"updatedAt"`
	Step      int           `json:"step"`
	Author    *UserResponse `json:"author,omitempty"`
}

// CommentCreateRequest 는 댓글 생성 요청입니다
type CommentCreateRequest struct {
	Content string `json:"content" binding:"required"`
	Step    int    `json:"step" binding:"min=0"`
}

// CommentUpdateRequest 는 댓글 수정 요청입니다
type CommentUpdateRequest struct {
	Content string `json:"content" binding:"required"`
}
