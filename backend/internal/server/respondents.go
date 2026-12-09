package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create RespondentsServer registering CRUD, soft-delete, and amend HTTP routes for respondents
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type RespondentsServer struct {
	Port   string
	Router *http.ServeMux
}

func NewRespondentsServer(port string, db *sql.DB) *RespondentsServer {
	mux := http.NewServeMux()

	repo := repository.NewRespondentsRepository(db)
	svc := service.NewRespondentsService(repo)
	h := handler.NewRespondentsHandler(svc)

	mux.HandleFunc("GET /api/v1/respondents", h.ViewAllRespondentsHandler)
	mux.HandleFunc("GET /api/v1/respondents/{id}", h.ViewByIdRespondentsHandler)
	mux.HandleFunc("POST /api/v1/respondents", h.CreateRespondentsHandler)
	mux.HandleFunc("PUT /api/v1/respondents/{id}", h.UpdateByIdRespondentsHandler)
	mux.HandleFunc("DELETE /api/v1/respondents/{id}", h.DeleteByIdRespondentsHandler)
	mux.HandleFunc("PATCH /api/v1/respondents/{id}", h.AmendByIdRespondentsHandler)

	return &RespondentsServer{
		Port:   port,
		Router: mux,
	}
}

func (s *RespondentsServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
