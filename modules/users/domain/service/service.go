package service

import (
	"ModuGin/modules/users/domain/entity"
	"ModuGin/modules/users/domain/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUserByID(id uint) (*entity.User, error) {
	return s.repo.FindByID(id)
}
