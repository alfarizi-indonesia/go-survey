package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeExpenseTransactionsServer registering CRUD and amend HTTP routes for cube_expense_transactions
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type CubeExpenseTransactionsServer struct {
	Port   string
	Router *http.ServeMux
}

func NewCubeExpenseTransactionsServer(port string, db *sql.DB) *CubeExpenseTransactionsServer {
	mux := http.NewServeMux()

	repo := repository.NewCubeExpenseTransactionsRepository(db)
	svc := service.NewCubeExpenseTransactionsService(repo)
	h := handler.NewCubeExpenseTransactionsHandler(svc)

	mux.HandleFunc("GET /api/v1/cube-expense-transactions", h.ViewAllCubeExpenseTransactionsHandler)
	mux.HandleFunc("GET /api/v1/cube-expense-transactions/{id}", h.ViewByIdCubeExpenseTransactionsHandler)
	mux.HandleFunc("POST /api/v1/cube-expense-transactions", h.CreateCubeExpenseTransactionsHandler)
	mux.HandleFunc("PUT /api/v1/cube-expense-transactions/{id}", h.UpdateByIdCubeExpenseTransactionsHandler)
	mux.HandleFunc("DELETE /api/v1/cube-expense-transactions/{id}", h.DeleteByIdCubeExpenseTransactionsHandler)
	mux.HandleFunc("PATCH /api/v1/cube-expense-transactions/{id}", h.AmendByIdCubeExpenseTransactionsHandler)

	return &CubeExpenseTransactionsServer{
		Port:   port,
		Router: mux,
	}
}

func (s *CubeExpenseTransactionsServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
