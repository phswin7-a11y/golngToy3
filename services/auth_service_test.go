package services

import (
	"testing"

	"golangToy3/config"
	"golangToy3/models"
	"golangToy3/repositories"

	"gorm.io/gorm"
)

type mockUserRepo struct {
	user *models.User
}

func (m *mockUserRepo) CreateUser(user *models.User) error {
	return nil
}

func (m *mockUserRepo) GetUserByID(userIdx int) (*models.User, error) {
	if m.user != nil && m.user.UserIdx == userIdx {
		return m.user, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUserRepo) GetUserByUserID(userID string) (*models.User, error) {
	if m.user != nil && m.user.UserID == userID {
		return m.user, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUserRepo) GetAllUsers(page, pageSize int) ([]models.User, int64, error) {
	return nil, 0, nil
}

func (m *mockUserRepo) UpdateUser(userIdx int, user *models.User) error {
	return nil
}

func (m *mockUserRepo) DeleteUser(userIdx int) error {
	return nil
}

func (m *mockUserRepo) WithTx(tx *gorm.DB) repositories.UserRepository {
	return m
}

func TestAuthService_LoginAndRefreshToken(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-secret")
	t.Setenv("ACCESS_TOKEN_TTL", "15m")
	t.Setenv("REFRESH_TOKEN_TTL", "2h")

	if err := config.LoadEnv(); err != nil {
		t.Fatalf("LoadEnv failed: %v", err)
	}

	proto := &authService{}
	hashed := proto.hashPassword("password123")
	user := &models.User{
		UserIdx:  1,
		UserID:   "testuser",
		Password: hashed,
	}

	repo := &mockUserRepo{user: user}
	authSvc := NewAuthService(repo)

	loginResp, err := authSvc.Login(&models.UserLoginRequest{UserID: "testuser", Password: "password123"})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if loginResp.AccessToken == "" || loginResp.RefreshToken == "" {
		t.Fatal("expected non-empty tokens")
	}

	if loginResp.AccessExpiresSec != int64(config.AccessTokenTTL().Seconds()) {
		t.Fatalf("expected access expires %v, got %d", config.AccessTokenTTL().Seconds(), loginResp.AccessExpiresSec)
	}

	refreshResp, err := authSvc.RefreshToken(&models.RefreshTokenRequest{RefreshToken: loginResp.RefreshToken})
	if err != nil {
		t.Fatalf("RefreshToken failed: %v", err)
	}

	if refreshResp.AccessToken == "" || refreshResp.RefreshToken == "" {
		t.Fatal("expected non-empty refreshed tokens")
	}
}

func TestAuthService_LoginWithWrongPassword(t *testing.T) {
	t.Setenv("JWT_SIGNING_KEY", "test-secret")
	t.Setenv("ACCESS_TOKEN_TTL", "15m")
	t.Setenv("REFRESH_TOKEN_TTL", "2h")

	if err := config.LoadEnv(); err != nil {
		t.Fatalf("LoadEnv failed: %v", err)
	}

	proto := &authService{}
	hashed := proto.hashPassword("password123")
	user := &models.User{
		UserIdx:  1,
		UserID:   "testuser",
		Password: hashed,
	}

	repo := &mockUserRepo{user: user}
	authSvc := NewAuthService(repo)

	_, err := authSvc.Login(&models.UserLoginRequest{UserID: "testuser", Password: "wrongpass"})
	if err == nil {
		t.Fatal("expected login error for wrong password")
	}

	if err.Error() != "비밀번호가 일치하지 않습니다" {
		t.Fatalf("expected wrong password error, got %v", err)
	}
}
