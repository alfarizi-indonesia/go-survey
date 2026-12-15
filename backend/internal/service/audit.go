package service

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Create AuditLogsService delegating CRUD and amend operations to AuditLogsRepository
import (
	"go-survey/internal/model"
	"go-survey/internal/repository"
)

type AuditLogsService struct {
	repo *repository.AuditLogsRepository
}

func NewAuditLogsService(repo *repository.AuditLogsRepository) *AuditLogsService {
	return &AuditLogsService{repo: repo}
}

func (s *AuditLogsService) ViewByIdAuditLogs(id string) (model.AuditLog, error) {
	return s.repo.ViewByIdAuditLogs(id)
}

func (s *AuditLogsService) ViewAllAuditLogs() ([]model.AuditLog, error) {
	return s.repo.ViewAllAuditLogs()
}

func (s *AuditLogsService) CreateAuditLogs(item model.AuditLog) (model.AuditLog, error) {
	return s.repo.CreateAuditLogs(item)
}

func (s *AuditLogsService) UpdateByIdAuditLogs(id string, item model.AuditLog) (model.AuditLog, error) {
	return s.repo.UpdateByIdAuditLogs(id, item)
}

func (s *AuditLogsService) DeleteByIdAuditLogs(id string) (model.AuditLog, error) {
	return s.repo.DeleteByIdAuditLogs(id)
}

func (s *AuditLogsService) AmendByIdAuditLogs(id string, item model.AuditLog) (model.AuditLog, error) {
	return s.repo.AmendByIdAuditLogs(id, item)
}
