package config

import (
	"time"
)

// JWTSigningKey 는 토큰 서명에 사용하는 비밀 키입니다
func JWTSigningKey() string {
	return GetEnv("JWT_SIGNING_KEY", "toy_login!@#")
}

// AccessTokenTTL 는 액세스 토큰 만료 기간을 반환합니다
func AccessTokenTTL() time.Duration {
	//return parseDuration("ACCESS_TOKEN_TTL", time.Hour)
	return parseDuration("ACCESS_TOKEN_TTL", time.Second*15)
}

// RefreshTokenTTL 는 리프레시 토큰 만료 기간을 반환합니다
func RefreshTokenTTL() time.Duration {
	return parseDuration("REFRESH_TOKEN_TTL", 3*time.Hour)
}

func parseDuration(key string, fallback time.Duration) time.Duration {
	if raw := GetEnv(key, ""); raw != "" {
		if value, err := time.ParseDuration(raw); err == nil {
			return value
		}
	}
	return fallback
}
