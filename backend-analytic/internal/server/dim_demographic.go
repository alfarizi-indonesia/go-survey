package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDemographicServer registering CRUD and amend HTTP routes for dim_demographic
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type DimDemographicServer struct {
	Port   string
	Router *http.ServeMux
}

func NewDimDemographicServer(port string, db *sql.DB) *DimDemographicServer {
	mux := http.NewServeMux()

	repo := repository.NewDimDemographicRepository(db)
	svc := service.NewDimDemographicService(repo)
	h := handler.NewDimDemographicHandler(svc)

	mux.HandleFunc("GET /api/v1/dim-demographic", h.ViewAllDimDemographicHandler)
	mux.HandleFunc("GET /api/v1/dim-demographic/{id}", h.ViewByIdDimDemographicHandler)
	mux.HandleFunc("POST /api/v1/dim-demographic", h.CreateDimDemographicHandler)
	mux.HandleFunc("PUT /api/v1/dim-demographic/{id}", h.UpdateByIdDimDemographicHandler)
	mux.HandleFunc("DELETE /api/v1/dim-demographic/{id}", h.DeleteByIdDimDemographicHandler)
	mux.HandleFunc("PATCH /api/v1/dim-demographic/{id}", h.AmendByIdDimDemographicHandler)

	return &DimDemographicServer{
		Port:   port,
		Router: mux,
	}
}

func (s *DimDemographicServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
