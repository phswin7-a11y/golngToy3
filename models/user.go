package models

import "time"

// User 는 사용자 정보를 나타내는 모델입니다
type User struct {
	UserIdx   int        `gorm:"column:user_idx;primaryKey" json:"userId"`
	UserID    string     `gorm:"column:user_id;unique" json:"userIdStr" binding:"required"`
	Username  string     `gorm:"column:username" json:"username" binding:"required"`
	Email     string     `gorm:"column:email" json:"email" binding:"required,email"`
	Password  string     `gorm:"column:password" json:"-" binding:"required"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime:milli" json:"createdAt"`
	LastLogin *time.Time `gorm:"column:last_login" json:"lastLogin"`
}

// TableName 은 테이블 이름을 명시합니다
func (User) TableName() string {
	return "t_user"
}

// UserResponse 는 API 응답용 사용자 정보입니다 (비밀번호 제외)
type UserResponse struct {
	UserIdx   int        `json:"userId"`
	UserID    string     `json:"userIdStr"`
	Username  string     `json:"username"`
	Email     string     `json:"email"`
	CreatedAt time.Time  `json:"createdAt"`
	LastLogin *time.Time `json:"lastLogin"`
}

// UserCreateRequest 는 사용자 생성 요청입니다
type UserCreateRequest struct {
	UserID   string `json:"userIdStr" binding:"required"`
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// UserUpdateRequest 는 사용자 수정 요청입니다
type UserUpdateRequest struct {
	Username string `json:"username"`
	Email    string `json:"email" binding:"email"`
	Password string `json:"password" binding:"min=6"`
}
