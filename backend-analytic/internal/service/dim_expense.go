package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimExpenseService delegating CRUD and amend operations to DimExpenseRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type DimExpenseService struct {
	repo *repository.DimExpenseRepository
}

func NewDimExpenseService(repo *repository.DimExpenseRepository) *DimExpenseService {
	return &DimExpenseService{repo: repo}
}

func (s *DimExpenseService) ViewByIdDimExpense(id string) (model.DimExpense, error) {
	return s.repo.ViewByIdDimExpense(id)
}

func (s *DimExpenseService) ViewAllDimExpense() ([]model.DimExpense, error) {
	return s.repo.ViewAllDimExpense()
}

func (s *DimExpenseService) CreateDimExpense(item model.DimExpense) (model.DimExpense, error) {
	return s.repo.CreateDimExpense(item)
}

func (s *DimExpenseService) UpdateByIdDimExpense(id string, item model.DimExpense) (model.DimExpense, error) {
	return s.repo.UpdateByIdDimExpense(id, item)
}

func (s *DimExpenseService) DeleteByIdDimExpense(id string, item model.DimExpense) (model.DimExpense, error) {
	return s.repo.DeleteByIdDimExpense(id, item)
}

func (s *DimExpenseService) AmendByIdDimExpense(id string, item model.DimExpense) (model.DimExpense, error) {
	return s.repo.AmendByIdDimExpense(id, item)
}
