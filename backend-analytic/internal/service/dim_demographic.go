package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDemographicService delegating CRUD and amend operations to DimDemographicRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type DimDemographicService struct {
	repo *repository.DimDemographicRepository
}

func NewDimDemographicService(repo *repository.DimDemographicRepository) *DimDemographicService {
	return &DimDemographicService{repo: repo}
}

func (s *DimDemographicService) ViewByIdDimDemographic(id string) (model.DimDemographic, error) {
	return s.repo.ViewByIdDimDemographic(id)
}

func (s *DimDemographicService) ViewAllDimDemographic() ([]model.DimDemographic, error) {
	return s.repo.ViewAllDimDemographic()
}

func (s *DimDemographicService) CreateDimDemographic(item model.DimDemographic) (model.DimDemographic, error) {
	return s.repo.CreateDimDemographic(item)
}

func (s *DimDemographicService) UpdateByIdDimDemographic(id string, item model.DimDemographic) (model.DimDemographic, error) {
	return s.repo.UpdateByIdDimDemographic(id, item)
}

func (s *DimDemographicService) DeleteByIdDimDemographic(id string) (model.DimDemographic, error) {
	return s.repo.DeleteByIdDimDemographic(id)
}

func (s *DimDemographicService) AmendByIdDimDemographic(id string, item model.DimDemographic) (model.DimDemographic, error) {
	return s.repo.AmendByIdDimDemographic(id, item)
}
