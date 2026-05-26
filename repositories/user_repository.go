package repositories

import (
	"golangToy3/models"

	"gorm.io/gorm"
)

// UserRepository 는 사용자 데이터 접근 계층입니다
type UserRepository interface {
	// CreateUser 는 새로운 사용자를 생성합니다
	CreateUser(user *models.User) error

	// GetUserByID 는 사용자 IDX로 사용자를 조회합니다
	GetUserByID(userIdx int) (*models.User, error)

	// GetUserByUserID 는 사용자 ID로 사용자를 조회합니다
	GetUserByUserID(userID string) (*models.User, error)

	// GetAllUsers 는 모든 사용자를 페이지네이션과 함께 조회합니다
	GetAllUsers(page, pageSize int) ([]models.User, int64, error)

	// UpdateUser 는 사용자 정보를 수정합니다
	UpdateUser(userIdx int, user *models.User) error

	// DeleteUser 는 사용자를 삭제합니다
	DeleteUser(userIdx int) error

	// WithTx 는 트랜잭션을 사용하는 복제 리포지토리를 반환합니다
	WithTx(tx *gorm.DB) UserRepository
}

// userRepository 는 UserRepository를 구현합니다
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 는 UserRepository 인스턴스를 생성합니다
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// WithTx 는 트랜잭션을 사용하는 UserRepository 복제본을 반환합니다
func (r *userRepository) WithTx(tx *gorm.DB) UserRepository {
	return &userRepository{db: tx}
}

// CreateUser 는 새로운 사용자를 생성합니다
func (r *userRepository) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

// GetUserByID 는 사용자 IDX로 사용자를 조회합니다
func (r *userRepository) GetUserByID(userIdx int) (*models.User, error) {
	var user models.User
	err := r.db.Where("user_idx = ?", userIdx).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUserID 는 사용자 ID로 사용자를 조회합니다
func (r *userRepository) GetUserByUserID(userID string) (*models.User, error) {
	var user models.User
	err := r.db.Where("user_id = ?", userID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetAllUsers 는 모든 사용자를 페이지네이션과 함께 조회합니다
func (r *userRepository) GetAllUsers(page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	if err := r.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// UpdateUser 는 사용자 정보를 수정합니다
func (r *userRepository) UpdateUser(userIdx int, user *models.User) error {
	return r.db.Where("user_idx = ?", userIdx).Updates(user).Error
}

// DeleteUser 는 사용자를 삭제합니다
func (r *userRepository) DeleteUser(userIdx int) error {
	return r.db.Where("user_idx = ?", userIdx).Delete(&models.User{}).Error
}
