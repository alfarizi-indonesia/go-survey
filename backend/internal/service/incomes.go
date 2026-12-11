package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create IncomesService delegating CRUD, soft-delete, and amend operations to IncomesRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type IncomesService struct {
	repo *repository.IncomesRepository
}

func NewIncomesService(repo *repository.IncomesRepository) *IncomesService {
	return &IncomesService{repo: repo}
}

func (s *IncomesService) ViewByIdIncomes(id string) (model.Income, error) {
	return s.repo.ViewByIdIncomes(id)
}

func (s *IncomesService) ViewAllIncomes() ([]model.Income, error) {
	return s.repo.ViewAllIncomes()
}

func (s *IncomesService) CreateIncomes(item model.Income) (model.Income, error) {
	return s.repo.CreateIncomes(item)
}

func (s *IncomesService) UpdateByIdIncomes(id string, item model.Income) (model.Income, error) {
	return s.repo.UpdateByIdIncomes(id, item)
}

func (s *IncomesService) DeleteByIdIncomes(id string, item model.Income) (model.Income, error) {
	return s.repo.DeleteByIdIncomes(id, item)
}

func (s *IncomesService) AmendByIdIncomes(id string, item model.Income) (model.Income, error) {
	return s.repo.AmendByIdIncomes(id, item)
}
