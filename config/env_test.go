package config

import (
	"testing"
	"time"
)

func TestLoadEnv_DefaultsAndOverrides(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("SERVER_PORT", "9999")
	t.Setenv("JWT_SIGNING_KEY", "test-secret")
	t.Setenv("ACCESS_TOKEN_TTL", "30m")
	t.Setenv("REFRESH_TOKEN_TTL", "9h")

	if err := LoadEnv(); err != nil {
		t.Fatalf("LoadEnv failed: %v", err)
	}

	if !IsProduction() {
		t.Fatal("expected production environment")
	}

	if AppEnv() != "production" {
		t.Fatalf("expected AppEnv production, got %q", AppEnv())
	}

	if ServerPort() != "9999" {
		t.Fatalf("expected port 9999, got %q", ServerPort())
	}

	if JWTSigningKey() != "test-secret" {
		t.Fatalf("expected JWT_SIGNING_KEY to be test-secret, got %q", JWTSigningKey())
	}

	if AccessTokenTTL() != 30*time.Minute {
		t.Fatalf("expected access token ttl 30m, got %v", AccessTokenTTL())
	}

	if RefreshTokenTTL() != 9*time.Hour {
		t.Fatalf("expected refresh token ttl 9h, got %v", RefreshTokenTTL())
	}
}
