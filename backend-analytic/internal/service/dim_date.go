package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDateService delegating CRUD and amend operations to DimDateRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type DimDateService struct {
	repo *repository.DimDateRepository
}

func NewDimDateService(repo *repository.DimDateRepository) *DimDateService {
	return &DimDateService{repo: repo}
}

func (s *DimDateService) ViewByIdDimDate(id string) (model.DimDate, error) {
	return s.repo.ViewByIdDimDate(id)
}

func (s *DimDateService) ViewAllDimDate() ([]model.DimDate, error) {
	return s.repo.ViewAllDimDate()
}

func (s *DimDateService) CreateDimDate(item model.DimDate) (model.DimDate, error) {
	return s.repo.CreateDimDate(item)
}

func (s *DimDateService) UpdateByIdDimDate(id string, item model.DimDate) (model.DimDate, error) {
	return s.repo.UpdateByIdDimDate(id, item)
}

func (s *DimDateService) DeleteByIdDimDate(id string) (model.DimDate, error) {
	return s.repo.DeleteByIdDimDate(id)
}

func (s *DimDateService) AmendByIdDimDate(id string, item model.DimDate) (model.DimDate, error) {
	return s.repo.AmendByIdDimDate(id, item)
}
