package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRegionServer registering CRUD and amend HTTP routes for dim_region
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type DimRegionServer struct {
	Port   string
	Router *http.ServeMux
}

func NewDimRegionServer(port string, db *sql.DB) *DimRegionServer {
	mux := http.NewServeMux()

	repo := repository.NewDimRegionRepository(db)
	svc := service.NewDimRegionService(repo)
	h := handler.NewDimRegionHandler(svc)

	mux.HandleFunc("GET /api/v1/dim-region", h.ViewAllDimRegionHandler)
	mux.HandleFunc("GET /api/v1/dim-region/{id}", h.ViewByIdDimRegionHandler)
	mux.HandleFunc("POST /api/v1/dim-region", h.CreateDimRegionHandler)
	mux.HandleFunc("PUT /api/v1/dim-region/{id}", h.UpdateByIdDimRegionHandler)
	mux.HandleFunc("DELETE /api/v1/dim-region/{id}", h.DeleteByIdDimRegionHandler)
	mux.HandleFunc("PATCH /api/v1/dim-region/{id}", h.AmendByIdDimRegionHandler)

	return &DimRegionServer{
		Port:   port,
		Router: mux,
	}
}

func (s *DimRegionServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
