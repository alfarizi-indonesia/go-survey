package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 08.12.2026
/// Updated Desc : Update internal package import paths from survei-bi to go-survey
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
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

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add InsertAuthUsers service method
func (s *AuthService) InsertAuthUsers(user model.AuthUser) (model.AuthUser, error) {
	return s.repo.InsertAuthUsers(user)
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add UpdateByIdAuthUsers service method
func (s *AuthService) UpdateByIdAuthUsers(id string, user model.AuthUser) (model.AuthUser, error) {
	return s.repo.UpdateByIdAuthUsers(id, user)
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add DeleteByIdAuthUsers service method
func (s *AuthService) DeleteByIdAuthUsers(id string, user model.AuthUser) (model.AuthUser, error) {
	return s.repo.DeleteByIdAuthUsers(id, user)
}
