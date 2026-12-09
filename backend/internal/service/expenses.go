package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create ExpensesService delegating CRUD, soft-delete, and amend operations to ExpensesRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type ExpensesService struct {
	repo *repository.ExpensesRepository
}

func NewExpensesService(repo *repository.ExpensesRepository) *ExpensesService {
	return &ExpensesService{repo: repo}
}

func (s *ExpensesService) ViewByIdExpenses(id string) (model.Expense, error) {
	return s.repo.ViewByIdExpenses(id)
}

func (s *ExpensesService) ViewAllExpenses() ([]model.Expense, error) {
	return s.repo.ViewAllExpenses()
}

func (s *ExpensesService) CreateExpenses(item model.Expense) (model.Expense, error) {
	return s.repo.CreateExpenses(item)
}

func (s *ExpensesService) UpdateByIdExpenses(id string, item model.Expense) (model.Expense, error) {
	return s.repo.UpdateByIdExpenses(id, item)
}

func (s *ExpensesService) DeleteByIdExpenses(id string, item model.Expense) (model.Expense, error) {
	return s.repo.DeleteByIdExpenses(id, item)
}

func (s *ExpensesService) AmendByIdExpenses(id string, item model.Expense) (model.Expense, error) {
	return s.repo.AmendByIdExpenses(id, item)
}
