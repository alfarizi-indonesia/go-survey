package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create EducationsService delegating CRUD, soft-delete, and amend operations to EducationsRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type EducationsService struct {
	repo *repository.EducationsRepository
}

func NewEducationsService(repo *repository.EducationsRepository) *EducationsService {
	return &EducationsService{repo: repo}
}

func (s *EducationsService) ViewByIdEducations(id string) (model.Education, error) {
	return s.repo.ViewByIdEducations(id)
}

func (s *EducationsService) ViewAllEducations() ([]model.Education, error) {
	return s.repo.ViewAllEducations()
}

func (s *EducationsService) CreateEducations(item model.Education) (model.Education, error) {
	return s.repo.CreateEducations(item)
}

func (s *EducationsService) UpdateByIdEducations(id string, item model.Education) (model.Education, error) {
	return s.repo.UpdateByIdEducations(id, item)
}

func (s *EducationsService) DeleteByIdEducations(id string, item model.Education) (model.Education, error) {
	return s.repo.DeleteByIdEducations(id, item)
}

func (s *EducationsService) AmendByIdEducations(id string, item model.Education) (model.Education, error) {
	return s.repo.AmendByIdEducations(id, item)
}
