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

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename GetByIdAuthUsers to ViewByIdAuthUsers
func (s *AuthService) ViewByIdAuthUsers(id string) (model.AuthUser, error) {
	return s.repo.ViewByIdAuthUsers(id)
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename GetAllAuthUsers to ViewAllAuthUsers
func (s *AuthService) ViewAllAuthUsers() ([]model.AuthUser, error) {
	return s.repo.ViewAllAuthUsers()
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add InsertAuthUsers service method
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename InsertAuthUsers to CreateAuthUsers
func (s *AuthService) CreateAuthUsers(user model.AuthUser) (model.AuthUser, error) {
	return s.repo.CreateAuthUsers(user)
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

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdAuthUsers service method
func (s *AuthService) AmendByIdAuthUsers(id string, user model.AuthUser) (model.AuthUser, error) {
	return s.repo.AmendByIdAuthUsers(id, user)
}
