package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDateServer registering CRUD and amend HTTP routes for dim_date
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type DimDateServer struct {
	Port   string
	Router *http.ServeMux
}

func NewDimDateServer(port string, db *sql.DB) *DimDateServer {
	mux := http.NewServeMux()

	repo := repository.NewDimDateRepository(db)
	svc := service.NewDimDateService(repo)
	h := handler.NewDimDateHandler(svc)

	mux.HandleFunc("GET /api/v1/dim-date", h.ViewAllDimDateHandler)
	mux.HandleFunc("GET /api/v1/dim-date/{id}", h.ViewByIdDimDateHandler)
	mux.HandleFunc("POST /api/v1/dim-date", h.CreateDimDateHandler)
	mux.HandleFunc("PUT /api/v1/dim-date/{id}", h.UpdateByIdDimDateHandler)
	mux.HandleFunc("DELETE /api/v1/dim-date/{id}", h.DeleteByIdDimDateHandler)
	mux.HandleFunc("PATCH /api/v1/dim-date/{id}", h.AmendByIdDimDateHandler)

	return &DimDateServer{
		Port:   port,
		Router: mux,
	}
}

func (s *DimDateServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
