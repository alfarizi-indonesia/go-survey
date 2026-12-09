package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create CommoditiesServer registering CRUD, soft-delete, and amend HTTP routes for commodities
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type CommoditiesServer struct {
	Port   string
	Router *http.ServeMux
}

func NewCommoditiesServer(port string, db *sql.DB) *CommoditiesServer {
	mux := http.NewServeMux()

	repo := repository.NewCommoditiesRepository(db)
	svc := service.NewCommoditiesService(repo)
	h := handler.NewCommoditiesHandler(svc)

	mux.HandleFunc("GET /api/v1/commodities", h.ViewAllCommoditiesHandler)
	mux.HandleFunc("GET /api/v1/commodities/{id}", h.ViewByIdCommoditiesHandler)
	mux.HandleFunc("POST /api/v1/commodities", h.CreateCommoditiesHandler)
	mux.HandleFunc("PUT /api/v1/commodities/{id}", h.UpdateByIdCommoditiesHandler)
	mux.HandleFunc("DELETE /api/v1/commodities/{id}", h.DeleteByIdCommoditiesHandler)
	mux.HandleFunc("PATCH /api/v1/commodities/{id}", h.AmendByIdCommoditiesHandler)

	return &CommoditiesServer{
		Port:   port,
		Router: mux,
	}
}

func (s *CommoditiesServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
