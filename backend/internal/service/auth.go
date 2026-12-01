package service

import (
	"survei-bi/internal/model"
	"survei-bi/internal/repository"
)

type AuthService struct {
	repo *repository.AuthRepository
}

func NewAuthService(repo *repository.AuthRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) GetByIdAuthUsers(id string) (model.AuthUser, error) {
	return s.repo.GetByIdAuthUsers(id)
}

func (s *AuthService) GetAllAuthUsers() ([]model.AuthUser, error) {
	return s.repo.GetAllAuthUsers()
}
