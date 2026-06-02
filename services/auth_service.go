package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"golangToy3/config"
	"golangToy3/models"
	"golangToy3/repositories"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AuthService 는 인증 비즈니스 로직을 담당합니다
type AuthService interface {
	Register(req *models.UserCreateRequest) (*models.UserResponse, error)
	Login(req *models.UserLoginRequest) (*models.TokenResponse, error)
	RefreshToken(req *models.RefreshTokenRequest) (*models.TokenResponse, error)
}

// authService 는 AuthService를 구현합니다
type authService struct {
	userRepo repositories.UserRepository
}

// NewAuthService 는 AuthService 인스턴스를 생성합니다
func NewAuthService(userRepo repositories.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

// Register 는 새로운 사용자를 등록합니다
func (s *authService) Register(req *models.UserCreateRequest) (*models.UserResponse, error) {
	// 중복 확인
	_, err := s.userRepo.GetUserByUserID(req.UserID)
	if err == nil {
		return nil, errors.New("이미 존재하는 사용자 ID입니다")
	}

	// 새 사용자 생성
	user := &models.User{
		UserID:   req.UserID,
		Username: req.Username,
		Email:    req.Email,
		Password: s.passwordHash(req.Password),
	}

	// DB 저장
	err = s.userRepo.CreateUser(user)
	if err != nil {
		return nil, errors.New("사용자 생성에 실패했습니다: " + err.Error())
	}

	// 생성된 사용자 정보 조회 (UserIdx 포함)
	createdUser, err := s.userRepo.GetUserByUserID(req.UserID)
	if err != nil {
		return nil, errors.New("생성된 사용자 정보를 조회할 수 없습니다")
	}

	return &models.UserResponse{
		UserIdx:   createdUser.UserIdx,
		UserID:    createdUser.UserID,
		Username:  createdUser.Username,
		Email:     createdUser.Email,
		CreatedAt: createdUser.CreatedAt,
		LastLogin: createdUser.LastLogin,
	}, nil
}

// hashPassword 는 비밀번호를 해시합니다
func (s *authService) hashPassword(password string) string {
	h := sha256.Sum256([]byte(password))
	return hex.EncodeToString(h[:])
}

func (s *authService) passwordHash(password string) string {
	return s.hashPassword(password)
}

// Login 는 사용자 로그인 후 토큰을 생성합니다
func (s *authService) Login(req *models.UserLoginRequest) (*models.TokenResponse, error) {
	user, err := s.userRepo.GetUserByUserID(req.UserID)
	if err != nil {
		return nil, errors.New("사용자 정보를 찾을 수 없습니다")
	}

	if user.Password != s.passwordHash(req.Password) {
		return nil, errors.New("비밀번호가 일치하지 않습니다")
	}

	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		return nil, err
	}

	return &models.TokenResponse{
		AccessToken:       accessToken,
		RefreshToken:      refreshToken,
		AccessExpiresSec:  int64(config.AccessTokenTTL().Seconds()),
		RefreshExpiresSec: int64(config.RefreshTokenTTL().Seconds()),
	}, nil
}

// RefreshToken 는 리프레시 토큰으로 새 토큰을 생성합니다
func (s *authService) RefreshToken(req *models.RefreshTokenRequest) (*models.TokenResponse, error) {
	claims, err := parseToken(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetUserByUserID(claims.UserID)
	if err != nil {
		return nil, errors.New("사용자 정보를 찾을 수 없습니다")
	}

	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		return nil, err
	}

	return &models.TokenResponse{
		AccessToken:       accessToken,
		RefreshToken:      refreshToken,
		AccessExpiresSec:  int64(config.AccessTokenTTL().Seconds()),
		RefreshExpiresSec: int64(config.RefreshTokenTTL().Seconds()),
	}, nil
}

// authClaims 는 JWT 토큰에 저장할 클레임입니다
type authClaims struct {
	UserIdx int    `json:"userIdx"`
	UserID  string `json:"userId"`
	jwt.RegisteredClaims
}

func (s *authService) generateTokens(user *models.User) (string, string, error) {
	accessToken, err := createToken(user, config.AccessTokenTTL())
	if err != nil {
		return "", "", err
	}

	refreshToken, err := createToken(user, config.RefreshTokenTTL())
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func createToken(user *models.User, ttl time.Duration) (string, error) {
	claims := authClaims{
		UserIdx: user.UserIdx,
		UserID:  user.UserID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   strconv.Itoa(user.UserIdx),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.JWTSigningKey()))
}

func parseToken(tokenString string) (*authClaims, error) {
	claims := &authClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("유효하지 않은 토큰 서명입니다")
		}
		return []byte(config.JWTSigningKey()), nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
