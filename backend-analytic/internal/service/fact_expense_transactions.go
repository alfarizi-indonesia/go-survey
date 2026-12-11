package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactExpenseTransactionsService delegating CRUD and amend operations to FactExpenseTransactionsRepository
import (
	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/repository"
)

type FactExpenseTransactionsService struct {
	repo *repository.FactExpenseTransactionsRepository
}

func NewFactExpenseTransactionsService(repo *repository.FactExpenseTransactionsRepository) *FactExpenseTransactionsService {
	return &FactExpenseTransactionsService{repo: repo}
}

func (s *FactExpenseTransactionsService) ViewByIdFactExpenseTransactions(id string) (model.FactExpenseTransaction, error) {
	return s.repo.ViewByIdFactExpenseTransactions(id)
}

func (s *FactExpenseTransactionsService) ViewAllFactExpenseTransactions() ([]model.FactExpenseTransaction, error) {
	return s.repo.ViewAllFactExpenseTransactions()
}

func (s *FactExpenseTransactionsService) CreateFactExpenseTransactions(item model.FactExpenseTransaction) (model.FactExpenseTransaction, error) {
	return s.repo.CreateFactExpenseTransactions(item)
}

func (s *FactExpenseTransactionsService) UpdateByIdFactExpenseTransactions(id string, item model.FactExpenseTransaction) (model.FactExpenseTransaction, error) {
	return s.repo.UpdateByIdFactExpenseTransactions(id, item)
}

func (s *FactExpenseTransactionsService) DeleteByIdFactExpenseTransactions(id string, item model.FactExpenseTransaction) (model.FactExpenseTransaction, error) {
	return s.repo.DeleteByIdFactExpenseTransactions(id, item)
}

func (s *FactExpenseTransactionsService) AmendByIdFactExpenseTransactions(id string, item model.FactExpenseTransaction) (model.FactExpenseTransaction, error) {
	return s.repo.AmendByIdFactExpenseTransactions(id, item)
}
