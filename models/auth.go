package models

// UserLoginRequest 는 로그인 요청 정보를 나타냅니다
type UserLoginRequest struct {
	UserID   string `json:"userIdStr" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RefreshTokenRequest 는 리프레시 토큰 갱신 요청입니다
type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// TokenResponse 는 로그인 또는 리프레시 응답에서 반환되는 토큰 정보입니다
type TokenResponse struct {
	AccessToken       string `json:"accessToken"`
	RefreshToken      string `json:"refreshToken"`
	AccessExpiresSec  int64  `json:"accessExpiresSec"`
	RefreshExpiresSec int64  `json:"refreshExpiresSec"`
}
