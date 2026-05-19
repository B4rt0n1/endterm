package service

import (
	"user-service/internal/model"
	"user-service/internal/repository"

	"github.com/google/uuid"
)

type UserService struct {
	Repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{Repo: repo}
}

func (s *UserService) Create(user *model.User) error {
	user.ID = uuid.New().String()

	return s.Repo.Create(user)
}

func (s *UserService) GetAll() ([]model.User, error) {
	return s.Repo.GetAll()
}

func (s *UserService) GetByID(id string) (*model.User, error) {
	return s.Repo.GetByID(id)
}

func (s *UserService) Update(id string, updated *model.User) error {
	user, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}

	user.FullName = updated.FullName
	user.Email = updated.Email
	user.Phone = updated.Phone
	user.Address = updated.Address

	return s.Repo.Update(user)
}

func (s *UserService) Delete(id string) error {
	return s.Repo.Delete(id)
}
