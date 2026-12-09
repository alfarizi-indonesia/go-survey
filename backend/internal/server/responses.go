package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create ResponsesServer registering CRUD, soft-delete, and amend HTTP routes for responses
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type ResponsesServer struct {
	Port   string
	Router *http.ServeMux
}

func NewResponsesServer(port string, db *sql.DB) *ResponsesServer {
	mux := http.NewServeMux()

	repo := repository.NewResponsesRepository(db)
	svc := service.NewResponsesService(repo)
	h := handler.NewResponsesHandler(svc)

	mux.HandleFunc("GET /api/v1/responses", h.ViewAllResponsesHandler)
	mux.HandleFunc("GET /api/v1/responses/{id}", h.ViewByIdResponsesHandler)
	mux.HandleFunc("POST /api/v1/responses", h.CreateResponsesHandler)
	mux.HandleFunc("PUT /api/v1/responses/{id}", h.UpdateByIdResponsesHandler)
	mux.HandleFunc("DELETE /api/v1/responses/{id}", h.DeleteByIdResponsesHandler)
	mux.HandleFunc("PATCH /api/v1/responses/{id}", h.AmendByIdResponsesHandler)

	return &ResponsesServer{
		Port:   port,
		Router: mux,
	}
}

func (s *ResponsesServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
