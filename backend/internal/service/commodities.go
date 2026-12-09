package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create CommoditiesService delegating CRUD, soft-delete, and amend operations to CommoditiesRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type CommoditiesService struct {
	repo *repository.CommoditiesRepository
}

func NewCommoditiesService(repo *repository.CommoditiesRepository) *CommoditiesService {
	return &CommoditiesService{repo: repo}
}

func (s *CommoditiesService) ViewByIdCommodities(id string) (model.Commodity, error) {
	return s.repo.ViewByIdCommodities(id)
}

func (s *CommoditiesService) ViewAllCommodities() ([]model.Commodity, error) {
	return s.repo.ViewAllCommodities()
}

func (s *CommoditiesService) CreateCommodities(item model.Commodity) (model.Commodity, error) {
	return s.repo.CreateCommodities(item)
}

func (s *CommoditiesService) UpdateByIdCommodities(id string, item model.Commodity) (model.Commodity, error) {
	return s.repo.UpdateByIdCommodities(id, item)
}

func (s *CommoditiesService) DeleteByIdCommodities(id string, item model.Commodity) (model.Commodity, error) {
	return s.repo.DeleteByIdCommodities(id, item)
}

func (s *CommoditiesService) AmendByIdCommodities(id string, item model.Commodity) (model.Commodity, error) {
	return s.repo.AmendByIdCommodities(id, item)
}
