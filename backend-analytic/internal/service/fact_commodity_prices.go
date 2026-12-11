package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactCommodityPricesService delegating CRUD and amend operations to FactCommodityPricesRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type FactCommodityPricesService struct {
	repo *repository.FactCommodityPricesRepository
}

func NewFactCommodityPricesService(repo *repository.FactCommodityPricesRepository) *FactCommodityPricesService {
	return &FactCommodityPricesService{repo: repo}
}

func (s *FactCommodityPricesService) ViewByIdFactCommodityPrices(id string) (model.FactCommodityPrice, error) {
	return s.repo.ViewByIdFactCommodityPrices(id)
}

func (s *FactCommodityPricesService) ViewAllFactCommodityPrices() ([]model.FactCommodityPrice, error) {
	return s.repo.ViewAllFactCommodityPrices()
}

func (s *FactCommodityPricesService) CreateFactCommodityPrices(item model.FactCommodityPrice) (model.FactCommodityPrice, error) {
	return s.repo.CreateFactCommodityPrices(item)
}

func (s *FactCommodityPricesService) UpdateByIdFactCommodityPrices(id string, item model.FactCommodityPrice) (model.FactCommodityPrice, error) {
	return s.repo.UpdateByIdFactCommodityPrices(id, item)
}

func (s *FactCommodityPricesService) DeleteByIdFactCommodityPrices(id string, item model.FactCommodityPrice) (model.FactCommodityPrice, error) {
	return s.repo.DeleteByIdFactCommodityPrices(id, item)
}

func (s *FactCommodityPricesService) AmendByIdFactCommodityPrices(id string, item model.FactCommodityPrice) (model.FactCommodityPrice, error) {
	return s.repo.AmendByIdFactCommodityPrices(id, item)
}
