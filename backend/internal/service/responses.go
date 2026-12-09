package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create ResponsesService delegating CRUD, soft-delete, and amend operations to ResponsesRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type ResponsesService struct {
	repo *repository.ResponsesRepository
}

func NewResponsesService(repo *repository.ResponsesRepository) *ResponsesService {
	return &ResponsesService{repo: repo}
}

func (s *ResponsesService) ViewByIdResponses(id string) (model.Response, error) {
	return s.repo.ViewByIdResponses(id)
}

func (s *ResponsesService) ViewAllResponses() ([]model.Response, error) {
	return s.repo.ViewAllResponses()
}

func (s *ResponsesService) CreateResponses(item model.Response) (model.Response, error) {
	return s.repo.CreateResponses(item)
}

func (s *ResponsesService) UpdateByIdResponses(id string, item model.Response) (model.Response, error) {
	return s.repo.UpdateByIdResponses(id, item)
}

func (s *ResponsesService) DeleteByIdResponses(id string, item model.Response) (model.Response, error) {
	return s.repo.DeleteByIdResponses(id, item)
}

func (s *ResponsesService) AmendByIdResponses(id string, item model.Response) (model.Response, error) {
	return s.repo.AmendByIdResponses(id, item)
}
