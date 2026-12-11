package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimCommodityService delegating CRUD and amend operations to DimCommodityRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type DimCommodityService struct {
	repo *repository.DimCommodityRepository
}

func NewDimCommodityService(repo *repository.DimCommodityRepository) *DimCommodityService {
	return &DimCommodityService{repo: repo}
}

func (s *DimCommodityService) ViewByIdDimCommodity(id string) (model.DimCommodity, error) {
	return s.repo.ViewByIdDimCommodity(id)
}

func (s *DimCommodityService) ViewAllDimCommodity() ([]model.DimCommodity, error) {
	return s.repo.ViewAllDimCommodity()
}

func (s *DimCommodityService) CreateDimCommodity(item model.DimCommodity) (model.DimCommodity, error) {
	return s.repo.CreateDimCommodity(item)
}

func (s *DimCommodityService) UpdateByIdDimCommodity(id string, item model.DimCommodity) (model.DimCommodity, error) {
	return s.repo.UpdateByIdDimCommodity(id, item)
}

func (s *DimCommodityService) DeleteByIdDimCommodity(id string, item model.DimCommodity) (model.DimCommodity, error) {
	return s.repo.DeleteByIdDimCommodity(id, item)
}

func (s *DimCommodityService) AmendByIdDimCommodity(id string, item model.DimCommodity) (model.DimCommodity, error) {
	return s.repo.AmendByIdDimCommodity(id, item)
}
