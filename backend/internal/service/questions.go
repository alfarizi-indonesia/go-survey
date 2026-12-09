package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create QuestionsService delegating CRUD, soft-delete, and amend operations to QuestionsRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type QuestionsService struct {
	repo *repository.QuestionsRepository
}

func NewQuestionsService(repo *repository.QuestionsRepository) *QuestionsService {
	return &QuestionsService{repo: repo}
}

func (s *QuestionsService) ViewByIdQuestions(id string) (model.Question, error) {
	return s.repo.ViewByIdQuestions(id)
}

func (s *QuestionsService) ViewAllQuestions() ([]model.Question, error) {
	return s.repo.ViewAllQuestions()
}

func (s *QuestionsService) CreateQuestions(item model.Question) (model.Question, error) {
	return s.repo.CreateQuestions(item)
}

func (s *QuestionsService) UpdateByIdQuestions(id string, item model.Question) (model.Question, error) {
	return s.repo.UpdateByIdQuestions(id, item)
}

func (s *QuestionsService) DeleteByIdQuestions(id string, item model.Question) (model.Question, error) {
	return s.repo.DeleteByIdQuestions(id, item)
}

func (s *QuestionsService) AmendByIdQuestions(id string, item model.Question) (model.Question, error) {
	return s.repo.AmendByIdQuestions(id, item)
}
