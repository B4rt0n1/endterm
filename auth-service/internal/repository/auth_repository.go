package repository

import (
	"auth-service/internal/model"

	"gorm.io/gorm"
)

type AuthRepository struct {
	DB *gorm.DB
}

func NewAuthRepository(db *gorm.DB) *AuthRepository {
	return &AuthRepository{DB: db}
}

func (r *AuthRepository) Create(user *model.User) error {
	return r.DB.Create(user).Error
}

func (r *AuthRepository) GetByEmail(email string) (*model.User, error) {
	var user model.User

	err := r.DB.Where("email = ?", email).First(&user).Error

	return &user, err
}

func (r *AuthRepository) GetByID(id string) (*model.User, error) {
	var user model.User

	err := r.DB.First(&user, "id = ?", id).Error

	return &user, err
}
