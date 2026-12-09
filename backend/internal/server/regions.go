package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create RegionsServer registering CRUD, soft-delete, and amend HTTP routes for regions
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type RegionsServer struct {
	Port   string
	Router *http.ServeMux
}

func NewRegionsServer(port string, db *sql.DB) *RegionsServer {
	mux := http.NewServeMux()

	repo := repository.NewRegionsRepository(db)
	svc := service.NewRegionsService(repo)
	h := handler.NewRegionsHandler(svc)

	mux.HandleFunc("GET /api/v1/regions", h.ViewAllRegionsHandler)
	mux.HandleFunc("GET /api/v1/regions/{id}", h.ViewByIdRegionsHandler)
	mux.HandleFunc("POST /api/v1/regions", h.CreateRegionsHandler)
	mux.HandleFunc("PUT /api/v1/regions/{id}", h.UpdateByIdRegionsHandler)
	mux.HandleFunc("DELETE /api/v1/regions/{id}", h.DeleteByIdRegionsHandler)
	mux.HandleFunc("PATCH /api/v1/regions/{id}", h.AmendByIdRegionsHandler)

	return &RegionsServer{
		Port:   port,
		Router: mux,
	}
}

func (s *RegionsServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
