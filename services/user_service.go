package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"golangToy3/models"
	"golangToy3/repositories"

	"gorm.io/gorm"
)

// UserService 는 사용자 비즈니스 로직을 담당합니다
type UserService interface {
	CreateUser(req *models.UserCreateRequest) (*models.UserResponse, error)
	GetUser(userIdx int) (*models.UserResponse, error)
	GetAllUsers(page, pageSize int) ([]models.UserResponse, int64, error)
	UpdateUser(userIdx int, req *models.UserUpdateRequest) (*models.UserResponse, error)
	DeleteUser(userIdx int) error
}

// userService 는 UserService를 구현합니다
type userService struct {
	db       *gorm.DB
	userRepo repositories.UserRepository
}

// NewUserService 는 UserService 인스턴스를 생성합니다
func NewUserService(db *gorm.DB, userRepo repositories.UserRepository) UserService {
	return &userService{db: db, userRepo: userRepo}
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
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	userRepoTx := s.userRepo.WithTx(tx)

	existingUser, err := userRepoTx.GetUserByUserID(req.UserID)
	if err == nil && existingUser != nil {
		tx.Rollback()
		return nil, errors.New("이미 존재하는 사용자 ID입니다")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		tx.Rollback()
		return nil, err
	}

	user := &models.User{
		UserID:   req.UserID,
		Username: req.Username,
		Email:    req.Email,
		Password: s.hashPassword(req.Password),
	}

	if err := userRepoTx.CreateUser(user); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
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

	responses := make([]models.UserResponse, len(users))
	for i, user := range users {
		responses[i] = *s.convertToResponse(&user)
	}

	return responses, total, nil
}

// UpdateUser 는 사용자 정보를 수정합니다
func (s *userService) UpdateUser(userIdx int, req *models.UserUpdateRequest) (*models.UserResponse, error) {
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	userRepoTx := s.userRepo.WithTx(tx)

	user, err := userRepoTx.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return nil, errors.New("사용자를 찾을 수 없습니다")
		}
		tx.Rollback()
		return nil, err
	}

	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Password != "" {
		user.Password = s.hashPassword(req.Password)
	}

	if err := userRepoTx.UpdateUser(userIdx, user); err != nil {
		tx.Rollback()
		return nil, err
	}

	updatedUser, err := userRepoTx.GetUserByID(userIdx)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return s.convertToResponse(updatedUser), nil
}

// DeleteUser 는 사용자를 삭제합니다
func (s *userService) DeleteUser(userIdx int) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	userRepoTx := s.userRepo.WithTx(tx)

	user, err := userRepoTx.GetUserByID(userIdx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tx.Rollback()
			return errors.New("사용자를 찾을 수 없습니다")
		}
		tx.Rollback()
		return err
	}

	if user == nil {
		tx.Rollback()
		return errors.New("사용자를 찾을 수 없습니다")
	}

	if err := userRepoTx.DeleteUser(userIdx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
