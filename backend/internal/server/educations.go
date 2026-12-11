package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create EducationsServer registering CRUD, soft-delete, and amend HTTP routes for ref_educations
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type EducationsServer struct {
	Port   string
	Router *http.ServeMux
}

func NewEducationsServer(port string, db *sql.DB) *EducationsServer {
	mux := http.NewServeMux()

	repo := repository.NewEducationsRepository(db)
	svc := service.NewEducationsService(repo)
	h := handler.NewEducationsHandler(svc)

	mux.HandleFunc("GET /api/v1/educations", h.ViewAllEducationsHandler)
	mux.HandleFunc("GET /api/v1/educations/{id}", h.ViewByIdEducationsHandler)
	mux.HandleFunc("POST /api/v1/educations", h.CreateEducationsHandler)
	mux.HandleFunc("PUT /api/v1/educations/{id}", h.UpdateByIdEducationsHandler)
	mux.HandleFunc("DELETE /api/v1/educations/{id}", h.DeleteByIdEducationsHandler)
	mux.HandleFunc("PATCH /api/v1/educations/{id}", h.AmendByIdEducationsHandler)

	return &EducationsServer{
		Port:   port,
		Router: mux,
	}
}

func (s *EducationsServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
