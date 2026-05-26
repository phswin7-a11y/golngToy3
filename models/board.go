package models

import "time"

// Board 는 게시글 정보를 나타내는 모델입니다
type Board struct {
	BoardID   int       `gorm:"column:board_id;primaryKey" json:"id"`
	UserIdx   int       `gorm:"column:user_idx" json:"userId"`
	Title     string    `gorm:"column:title" json:"title" binding:"required"`
	Content   string    `gorm:"column:content" json:"content" binding:"required"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime:milli" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime:milli" json:"updatedAt"`

	// 관계 설정
	User *User `gorm:"foreignKey:UserIdx;references:UserIdx" json:"author,omitempty"`
}

// TableName 은 테이블 이름을 명시합니다
func (Board) TableName() string {
	return "t_board"
}

// BoardResponse 는 API 응답용 게시글 정보입니다
type BoardResponse struct {
	ID        int           `json:"id"`
	UserIdx   int           `json:"userId"`
	Title     string        `json:"title"`
	Content   string        `json:"content"`
	CreatedAt time.Time     `json:"createdAt"`
	UpdatedAt time.Time     `json:"updatedAt"`
	Author    *UserResponse `json:"author,omitempty"`
}

// BoardCreateRequest 는 게시글 생성 요청입니다
type BoardCreateRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// BoardUpdateRequest 는 게시글 수정 요청입니다
type BoardUpdateRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}
