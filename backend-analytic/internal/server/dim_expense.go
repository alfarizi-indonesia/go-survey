package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimExpenseServer registering CRUD and amend HTTP routes for dim_expense
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type DimExpenseServer struct {
	Port   string
	Router *http.ServeMux
}

func NewDimExpenseServer(port string, db *sql.DB) *DimExpenseServer {
	mux := http.NewServeMux()

	repo := repository.NewDimExpenseRepository(db)
	svc := service.NewDimExpenseService(repo)
	h := handler.NewDimExpenseHandler(svc)

	mux.HandleFunc("GET /api/v1/dim-expense", h.ViewAllDimExpenseHandler)
	mux.HandleFunc("GET /api/v1/dim-expense/{id}", h.ViewByIdDimExpenseHandler)
	mux.HandleFunc("POST /api/v1/dim-expense", h.CreateDimExpenseHandler)
	mux.HandleFunc("PUT /api/v1/dim-expense/{id}", h.UpdateByIdDimExpenseHandler)
	mux.HandleFunc("DELETE /api/v1/dim-expense/{id}", h.DeleteByIdDimExpenseHandler)
	mux.HandleFunc("PATCH /api/v1/dim-expense/{id}", h.AmendByIdDimExpenseHandler)

	return &DimExpenseServer{
		Port:   port,
		Router: mux,
	}
}

func (s *DimExpenseServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
