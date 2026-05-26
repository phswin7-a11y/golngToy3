package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"golangToy3/models"
	"golangToy3/repositories"

	"gorm.io/gorm"
)

// userService 는 UserService를 구현합니다
type userService struct {
	userRepo repositories.UserRepository
}

// NewUserService 는 UserService 인스턴스를 생성합니다
func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

// hashPassword 는 비밀번호를 해시합니다
func (s *userService) hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

// convertToResponse 는 User를 UserResponse로 변환합니다
func (s *userService) convertToResponse(user *models.User) *models.UserResponse {
	return &models.UserResponse{
		UserIdx:   user.UserIdx,
		UserID:    user.UserID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		LastLogin: user.LastLogin,
	}
}

// CreateUser 는 새로운 사용자를 생성합니다
func (s *userService) CreateUser(req *models.UserCreateRequest) (*models.UserResponse, error) {
	// 중복 확인
	existingUser, err := s.userRepo.GetUserByUserID(req.UserID)
	if err == nil && existingUser != nil {
		return nil, errors.New("이미 존재하는 사용자 ID입니다")
	}

	// 사용자 생성
	user := &models.User{
		UserID:   req.UserID,
		Username: req.Username,
		Email:    req.Email,
		Password: s.hashPassword(req.Password),
	}

	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, err
	}

	return s.convertToResponse(user), nil
}

// GetUser 는 사용자를 조회합니다
func (s *userService) GetUser(userIdx int) (*models.UserResponse, error) {
	user, err := s.userRepo.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("사용자를 찾을 수 없습니다")
		}
		return nil, err
	}

	return s.convertToResponse(user), nil
}

// GetAllUsers 는 모든 사용자를 조회합니다
func (s *userService) GetAllUsers(page, pageSize int) ([]models.UserResponse, int64, error) {
	// 기본값 설정
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	users, total, err := s.userRepo.GetAllUsers(page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// User 배열을 UserResponse 배열로 변환
	responses := make([]models.UserResponse, len(users))
	for i, user := range users {
		responses[i] = *s.convertToResponse(&user)
	}

	return responses, total, nil
}

// UpdateUser 는 사용자 정보를 수정합니다
func (s *userService) UpdateUser(userIdx int, req *models.UserUpdateRequest) (*models.UserResponse, error) {
	// 기존 사용자 조회
	user, err := s.userRepo.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("사용자를 찾을 수 없습니다")
		}
		return nil, err
	}

	// 수정할 필드만 업데이트
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Password != "" {
		user.Password = s.hashPassword(req.Password)
	}

	// 업데이트
	if err := s.userRepo.UpdateUser(userIdx, user); err != nil {
		return nil, err
	}

	// 최종 정보 조회
	updatedUser, _ := s.userRepo.GetUserByID(userIdx)
	return s.convertToResponse(updatedUser), nil
}

// DeleteUser 는 사용자를 삭제합니다
func (s *userService) DeleteUser(userIdx int) error {
	// 사용자 존재 여부 확인
	user, err := s.userRepo.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("사용자를 찾을 수 없습니다")
		}
		return err
	}

	if user == nil {
		return errors.New("사용자를 찾을 수 없습니다")
	}

	return s.userRepo.DeleteUser(userIdx)
}
