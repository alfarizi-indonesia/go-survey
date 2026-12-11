package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeExpenseTransactionsService delegating CRUD and amend operations to CubeExpenseTransactionsRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type CubeExpenseTransactionsService struct {
	repo *repository.CubeExpenseTransactionsRepository
}

func NewCubeExpenseTransactionsService(repo *repository.CubeExpenseTransactionsRepository) *CubeExpenseTransactionsService {
	return &CubeExpenseTransactionsService{repo: repo}
}

func (s *CubeExpenseTransactionsService) ViewByIdCubeExpenseTransactions(id string) (model.CubeExpenseTransaction, error) {
	return s.repo.ViewByIdCubeExpenseTransactions(id)
}

func (s *CubeExpenseTransactionsService) ViewAllCubeExpenseTransactions() ([]model.CubeExpenseTransaction, error) {
	return s.repo.ViewAllCubeExpenseTransactions()
}

func (s *CubeExpenseTransactionsService) CreateCubeExpenseTransactions(item model.CubeExpenseTransaction) (model.CubeExpenseTransaction, error) {
	return s.repo.CreateCubeExpenseTransactions(item)
}

func (s *CubeExpenseTransactionsService) UpdateByIdCubeExpenseTransactions(id string, item model.CubeExpenseTransaction) (model.CubeExpenseTransaction, error) {
	return s.repo.UpdateByIdCubeExpenseTransactions(id, item)
}

func (s *CubeExpenseTransactionsService) DeleteByIdCubeExpenseTransactions(id string, item model.CubeExpenseTransaction) (model.CubeExpenseTransaction, error) {
	return s.repo.DeleteByIdCubeExpenseTransactions(id, item)
}

func (s *CubeExpenseTransactionsService) AmendByIdCubeExpenseTransactions(id string, item model.CubeExpenseTransaction) (model.CubeExpenseTransaction, error) {
	return s.repo.AmendByIdCubeExpenseTransactions(id, item)
}
