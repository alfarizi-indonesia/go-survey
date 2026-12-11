package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimCommodityServer registering CRUD and amend HTTP routes for dim_commodity
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type DimCommodityServer struct {
	Port   string
	Router *http.ServeMux
}

func NewDimCommodityServer(port string, db *sql.DB) *DimCommodityServer {
	mux := http.NewServeMux()

	repo := repository.NewDimCommodityRepository(db)
	svc := service.NewDimCommodityService(repo)
	h := handler.NewDimCommodityHandler(svc)

	mux.HandleFunc("GET /api/v1/dim-commodity", h.ViewAllDimCommodityHandler)
	mux.HandleFunc("GET /api/v1/dim-commodity/{id}", h.ViewByIdDimCommodityHandler)
	mux.HandleFunc("POST /api/v1/dim-commodity", h.CreateDimCommodityHandler)
	mux.HandleFunc("PUT /api/v1/dim-commodity/{id}", h.UpdateByIdDimCommodityHandler)
	mux.HandleFunc("DELETE /api/v1/dim-commodity/{id}", h.DeleteByIdDimCommodityHandler)
	mux.HandleFunc("PATCH /api/v1/dim-commodity/{id}", h.AmendByIdDimCommodityHandler)

	return &DimCommodityServer{
		Port:   port,
		Router: mux,
	}
}

func (s *DimCommodityServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
