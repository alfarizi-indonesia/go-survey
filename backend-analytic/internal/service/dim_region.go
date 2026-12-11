package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRegionService delegating CRUD and amend operations to DimRegionRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type DimRegionService struct {
	repo *repository.DimRegionRepository
}

func NewDimRegionService(repo *repository.DimRegionRepository) *DimRegionService {
	return &DimRegionService{repo: repo}
}

func (s *DimRegionService) ViewByIdDimRegion(id string) (model.DimRegion, error) {
	return s.repo.ViewByIdDimRegion(id)
}

func (s *DimRegionService) ViewAllDimRegion() ([]model.DimRegion, error) {
	return s.repo.ViewAllDimRegion()
}

func (s *DimRegionService) CreateDimRegion(item model.DimRegion) (model.DimRegion, error) {
	return s.repo.CreateDimRegion(item)
}

func (s *DimRegionService) UpdateByIdDimRegion(id string, item model.DimRegion) (model.DimRegion, error) {
	return s.repo.UpdateByIdDimRegion(id, item)
}

func (s *DimRegionService) DeleteByIdDimRegion(id string, item model.DimRegion) (model.DimRegion, error) {
	return s.repo.DeleteByIdDimRegion(id, item)
}

func (s *DimRegionService) AmendByIdDimRegion(id string, item model.DimRegion) (model.DimRegion, error) {
	return s.repo.AmendByIdDimRegion(id, item)
}
