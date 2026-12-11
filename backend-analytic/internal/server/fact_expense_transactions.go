package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactExpenseTransactionsServer registering CRUD and amend HTTP routes for fact_expense_transactions
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type FactExpenseTransactionsServer struct {
	Port   string
	Router *http.ServeMux
}

func NewFactExpenseTransactionsServer(port string, db *sql.DB) *FactExpenseTransactionsServer {
	mux := http.NewServeMux()

	repo := repository.NewFactExpenseTransactionsRepository(db)
	svc := service.NewFactExpenseTransactionsService(repo)
	h := handler.NewFactExpenseTransactionsHandler(svc)

	mux.HandleFunc("GET /api/v1/fact-expense-transactions", h.ViewAllFactExpenseTransactionsHandler)
	mux.HandleFunc("GET /api/v1/fact-expense-transactions/{id}", h.ViewByIdFactExpenseTransactionsHandler)
	mux.HandleFunc("POST /api/v1/fact-expense-transactions", h.CreateFactExpenseTransactionsHandler)
	mux.HandleFunc("PUT /api/v1/fact-expense-transactions/{id}", h.UpdateByIdFactExpenseTransactionsHandler)
	mux.HandleFunc("DELETE /api/v1/fact-expense-transactions/{id}", h.DeleteByIdFactExpenseTransactionsHandler)
	mux.HandleFunc("PATCH /api/v1/fact-expense-transactions/{id}", h.AmendByIdFactExpenseTransactionsHandler)

	return &FactExpenseTransactionsServer{
		Port:   port,
		Router: mux,
	}
}

func (s *FactExpenseTransactionsServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
