package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeCommodityPricesService delegating CRUD and amend operations to CubeCommodityPricesRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type CubeCommodityPricesService struct {
	repo *repository.CubeCommodityPricesRepository
}

func NewCubeCommodityPricesService(repo *repository.CubeCommodityPricesRepository) *CubeCommodityPricesService {
	return &CubeCommodityPricesService{repo: repo}
}

func (s *CubeCommodityPricesService) ViewByIdCubeCommodityPrices(id string) (model.CubeCommodityPrice, error) {
	return s.repo.ViewByIdCubeCommodityPrices(id)
}

func (s *CubeCommodityPricesService) ViewAllCubeCommodityPrices() ([]model.CubeCommodityPrice, error) {
	return s.repo.ViewAllCubeCommodityPrices()
}

func (s *CubeCommodityPricesService) CreateCubeCommodityPrices(item model.CubeCommodityPrice) (model.CubeCommodityPrice, error) {
	return s.repo.CreateCubeCommodityPrices(item)
}

func (s *CubeCommodityPricesService) UpdateByIdCubeCommodityPrices(id string, item model.CubeCommodityPrice) (model.CubeCommodityPrice, error) {
	return s.repo.UpdateByIdCubeCommodityPrices(id, item)
}

func (s *CubeCommodityPricesService) DeleteByIdCubeCommodityPrices(id string, item model.CubeCommodityPrice) (model.CubeCommodityPrice, error) {
	return s.repo.DeleteByIdCubeCommodityPrices(id, item)
}

func (s *CubeCommodityPricesService) AmendByIdCubeCommodityPrices(id string, item model.CubeCommodityPrice) (model.CubeCommodityPrice, error) {
	return s.repo.AmendByIdCubeCommodityPrices(id, item)
}
