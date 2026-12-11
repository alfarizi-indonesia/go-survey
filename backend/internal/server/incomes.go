package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create IncomesServer registering CRUD, soft-delete, and amend HTTP routes for ref_incomes
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type IncomesServer struct {
	Port   string
	Router *http.ServeMux
}

func NewIncomesServer(port string, db *sql.DB) *IncomesServer {
	mux := http.NewServeMux()

	repo := repository.NewIncomesRepository(db)
	svc := service.NewIncomesService(repo)
	h := handler.NewIncomesHandler(svc)

	mux.HandleFunc("GET /api/v1/incomes", h.ViewAllIncomesHandler)
	mux.HandleFunc("GET /api/v1/incomes/{id}", h.ViewByIdIncomesHandler)
	mux.HandleFunc("POST /api/v1/incomes", h.CreateIncomesHandler)
	mux.HandleFunc("PUT /api/v1/incomes/{id}", h.UpdateByIdIncomesHandler)
	mux.HandleFunc("DELETE /api/v1/incomes/{id}", h.DeleteByIdIncomesHandler)
	mux.HandleFunc("PATCH /api/v1/incomes/{id}", h.AmendByIdIncomesHandler)

	return &IncomesServer{
		Port:   port,
		Router: mux,
	}
}

func (s *IncomesServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
