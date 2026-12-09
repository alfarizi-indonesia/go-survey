package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create QuestionnairesService delegating CRUD, soft-delete, and amend operations to QuestionnairesRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type QuestionnairesService struct {
	repo *repository.QuestionnairesRepository
}

func NewQuestionnairesService(repo *repository.QuestionnairesRepository) *QuestionnairesService {
	return &QuestionnairesService{repo: repo}
}

func (s *QuestionnairesService) ViewByIdQuestionnaires(id string) (model.Questionnaire, error) {
	return s.repo.ViewByIdQuestionnaires(id)
}

func (s *QuestionnairesService) ViewAllQuestionnaires() ([]model.Questionnaire, error) {
	return s.repo.ViewAllQuestionnaires()
}

func (s *QuestionnairesService) CreateQuestionnaires(item model.Questionnaire) (model.Questionnaire, error) {
	return s.repo.CreateQuestionnaires(item)
}

func (s *QuestionnairesService) UpdateByIdQuestionnaires(id string, item model.Questionnaire) (model.Questionnaire, error) {
	return s.repo.UpdateByIdQuestionnaires(id, item)
}

func (s *QuestionnairesService) DeleteByIdQuestionnaires(id string, item model.Questionnaire) (model.Questionnaire, error) {
	return s.repo.DeleteByIdQuestionnaires(id, item)
}

func (s *QuestionnairesService) AmendByIdQuestionnaires(id string, item model.Questionnaire) (model.Questionnaire, error) {
	return s.repo.AmendByIdQuestionnaires(id, item)
}
