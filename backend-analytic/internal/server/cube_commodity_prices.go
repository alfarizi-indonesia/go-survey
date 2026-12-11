package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeCommodityPricesServer registering CRUD and amend HTTP routes for cube_commodity_prices
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type CubeCommodityPricesServer struct {
	Port   string
	Router *http.ServeMux
}

func NewCubeCommodityPricesServer(port string, db *sql.DB) *CubeCommodityPricesServer {
	mux := http.NewServeMux()

	repo := repository.NewCubeCommodityPricesRepository(db)
	svc := service.NewCubeCommodityPricesService(repo)
	h := handler.NewCubeCommodityPricesHandler(svc)

	mux.HandleFunc("GET /api/v1/cube-commodity-prices", h.ViewAllCubeCommodityPricesHandler)
	mux.HandleFunc("GET /api/v1/cube-commodity-prices/{id}", h.ViewByIdCubeCommodityPricesHandler)
	mux.HandleFunc("POST /api/v1/cube-commodity-prices", h.CreateCubeCommodityPricesHandler)
	mux.HandleFunc("PUT /api/v1/cube-commodity-prices/{id}", h.UpdateByIdCubeCommodityPricesHandler)
	mux.HandleFunc("DELETE /api/v1/cube-commodity-prices/{id}", h.DeleteByIdCubeCommodityPricesHandler)
	mux.HandleFunc("PATCH /api/v1/cube-commodity-prices/{id}", h.AmendByIdCubeCommodityPricesHandler)

	return &CubeCommodityPricesServer{
		Port:   port,
		Router: mux,
	}
}

func (s *CubeCommodityPricesServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
