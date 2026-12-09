package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create ExpensesServer registering CRUD, soft-delete, and amend HTTP routes for expenses
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type ExpensesServer struct {
	Port   string
	Router *http.ServeMux
}

func NewExpensesServer(port string, db *sql.DB) *ExpensesServer {
	mux := http.NewServeMux()

	repo := repository.NewExpensesRepository(db)
	svc := service.NewExpensesService(repo)
	h := handler.NewExpensesHandler(svc)

	mux.HandleFunc("GET /api/v1/expenses", h.ViewAllExpensesHandler)
	mux.HandleFunc("GET /api/v1/expenses/{id}", h.ViewByIdExpensesHandler)
	mux.HandleFunc("POST /api/v1/expenses", h.CreateExpensesHandler)
	mux.HandleFunc("PUT /api/v1/expenses/{id}", h.UpdateByIdExpensesHandler)
	mux.HandleFunc("DELETE /api/v1/expenses/{id}", h.DeleteByIdExpensesHandler)
	mux.HandleFunc("PATCH /api/v1/expenses/{id}", h.AmendByIdExpensesHandler)

	return &ExpensesServer{
		Port:   port,
		Router: mux,
	}
}

func (s *ExpensesServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
