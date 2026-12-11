package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRespondentService delegating CRUD and amend operations to DimRespondentRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type DimRespondentService struct {
	repo *repository.DimRespondentRepository
}

func NewDimRespondentService(repo *repository.DimRespondentRepository) *DimRespondentService {
	return &DimRespondentService{repo: repo}
}

func (s *DimRespondentService) ViewByIdDimRespondent(id string) (model.DimRespondent, error) {
	return s.repo.ViewByIdDimRespondent(id)
}

func (s *DimRespondentService) ViewAllDimRespondent() ([]model.DimRespondent, error) {
	return s.repo.ViewAllDimRespondent()
}

func (s *DimRespondentService) CreateDimRespondent(item model.DimRespondent) (model.DimRespondent, error) {
	return s.repo.CreateDimRespondent(item)
}

func (s *DimRespondentService) UpdateByIdDimRespondent(id string, item model.DimRespondent) (model.DimRespondent, error) {
	return s.repo.UpdateByIdDimRespondent(id, item)
}

func (s *DimRespondentService) DeleteByIdDimRespondent(id string, item model.DimRespondent) (model.DimRespondent, error) {
	return s.repo.DeleteByIdDimRespondent(id, item)
}

func (s *DimRespondentService) AmendByIdDimRespondent(id string, item model.DimRespondent) (model.DimRespondent, error) {
	return s.repo.AmendByIdDimRespondent(id, item)
}
