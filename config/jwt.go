package config

import "time"

const (
	// JWTSigningKey 는 토큰 서명에 사용하는 비밀 키입니다
	JWTSigningKey = "toy_login!@#"
)

var (
	AccessTokenTTL  = time.Hour
	RefreshTokenTTL = 3 * time.Hour
)
