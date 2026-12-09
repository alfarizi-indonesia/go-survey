package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create RegionsService delegating CRUD, soft-delete, and amend operations to RegionsRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type RegionsService struct {
	repo *repository.RegionsRepository
}

func NewRegionsService(repo *repository.RegionsRepository) *RegionsService {
	return &RegionsService{repo: repo}
}

func (s *RegionsService) ViewByIdRegions(id string) (model.Region, error) {
	return s.repo.ViewByIdRegions(id)
}

func (s *RegionsService) ViewAllRegions() ([]model.Region, error) {
	return s.repo.ViewAllRegions()
}

func (s *RegionsService) CreateRegions(item model.Region) (model.Region, error) {
	return s.repo.CreateRegions(item)
}

func (s *RegionsService) UpdateByIdRegions(id string, item model.Region) (model.Region, error) {
	return s.repo.UpdateByIdRegions(id, item)
}

func (s *RegionsService) DeleteByIdRegions(id string, item model.Region) (model.Region, error) {
	return s.repo.DeleteByIdRegions(id, item)
}

func (s *RegionsService) AmendByIdRegions(id string, item model.Region) (model.Region, error) {
	return s.repo.AmendByIdRegions(id, item)
}
