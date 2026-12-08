package repository

import (
	"errors"

	"gorm.io/gorm"

	"securedWhisker/user/internal/models"
)

// UserRepository provides persistence operations for models.User, mirroring
// Symfony's UserRepository.
type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByUsername returns the user with the given username, or (nil, nil) if
// none exists.
func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID returns the user with the given ID, or (nil, nil) if none exists.
func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.Preload("UserNotificationSubscriptions").First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByUniqid returns the user with the given public identifier, or (nil,
// nil) if none exists.
func (r *UserRepository) FindByUniqid(uniqid string) (*models.User, error) {
	var user models.User
	err := r.db.Where("uniqid = ?", uniqid).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Create persists a new user.
func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

// Save persists changes made to an existing user.
func (r *UserRepository) Save(user *models.User) error {
	return r.db.Save(user).Error
}
