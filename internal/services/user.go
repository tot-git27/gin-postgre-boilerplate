package services

import (
	"array-home-assessment/internal/model"
	"array-home-assessment/internal/repository"
	"context"
)

type UserService struct {
	Repo *repository.UserRepository
}

func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	user, err := s.Repo.GetByID(context.TODO(), id)
	if err != nil {
		return nil, err
	}

	return user, nil
}
