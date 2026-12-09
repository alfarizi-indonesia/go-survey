package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create RespondentsService delegating CRUD, soft-delete, and amend operations to RespondentsRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type RespondentsService struct {
	repo *repository.RespondentsRepository
}

func NewRespondentsService(repo *repository.RespondentsRepository) *RespondentsService {
	return &RespondentsService{repo: repo}
}

func (s *RespondentsService) ViewByIdRespondents(id string) (model.Respondent, error) {
	return s.repo.ViewByIdRespondents(id)
}

func (s *RespondentsService) ViewAllRespondents() ([]model.Respondent, error) {
	return s.repo.ViewAllRespondents()
}

func (s *RespondentsService) CreateRespondents(item model.Respondent) (model.Respondent, error) {
	return s.repo.CreateRespondents(item)
}

func (s *RespondentsService) UpdateByIdRespondents(id string, item model.Respondent) (model.Respondent, error) {
	return s.repo.UpdateByIdRespondents(id, item)
}

func (s *RespondentsService) DeleteByIdRespondents(id string, item model.Respondent) (model.Respondent, error) {
	return s.repo.DeleteByIdRespondents(id, item)
}

func (s *RespondentsService) AmendByIdRespondents(id string, item model.Respondent) (model.Respondent, error) {
	return s.repo.AmendByIdRespondents(id, item)
}
