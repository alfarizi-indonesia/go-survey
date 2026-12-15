package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Create AuditLogsServer registering CRUD and amend HTTP routes for audit_logs
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type AuditLogsServer struct {
	Port   string
	Router *http.ServeMux
}

func NewAuditLogsServer(port string, db *sql.DB) *AuditLogsServer {
	mux := http.NewServeMux()

	repo := repository.NewAuditLogsRepository(db)
	svc := service.NewAuditLogsService(repo)
	h := handler.NewAuditLogsHandler(svc)

	mux.HandleFunc("GET /api/v1/audit-logs", h.ViewAllAuditLogsHandler)
	mux.HandleFunc("GET /api/v1/audit-logs/{id}", h.ViewByIdAuditLogsHandler)
	mux.HandleFunc("POST /api/v1/audit-logs", h.CreateAuditLogsHandler)
	mux.HandleFunc("PUT /api/v1/audit-logs/{id}", h.UpdateByIdAuditLogsHandler)
	mux.HandleFunc("DELETE /api/v1/audit-logs/{id}", h.DeleteByIdAuditLogsHandler)
	mux.HandleFunc("PATCH /api/v1/audit-logs/{id}", h.AmendByIdAuditLogsHandler)

	return &AuditLogsServer{
		Port:   port,
		Router: mux,
	}
}

func (s *AuditLogsServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
