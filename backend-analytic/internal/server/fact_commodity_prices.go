package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactCommodityPricesServer registering CRUD and amend HTTP routes for fact_commodity_prices
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type FactCommodityPricesServer struct {
	Port   string
	Router *http.ServeMux
}

func NewFactCommodityPricesServer(port string, db *sql.DB) *FactCommodityPricesServer {
	mux := http.NewServeMux()

	repo := repository.NewFactCommodityPricesRepository(db)
	svc := service.NewFactCommodityPricesService(repo)
	h := handler.NewFactCommodityPricesHandler(svc)

	mux.HandleFunc("GET /api/v1/fact-commodity-prices", h.ViewAllFactCommodityPricesHandler)
	mux.HandleFunc("GET /api/v1/fact-commodity-prices/{id}", h.ViewByIdFactCommodityPricesHandler)
	mux.HandleFunc("POST /api/v1/fact-commodity-prices", h.CreateFactCommodityPricesHandler)
	mux.HandleFunc("PUT /api/v1/fact-commodity-prices/{id}", h.UpdateByIdFactCommodityPricesHandler)
	mux.HandleFunc("DELETE /api/v1/fact-commodity-prices/{id}", h.DeleteByIdFactCommodityPricesHandler)
	mux.HandleFunc("PATCH /api/v1/fact-commodity-prices/{id}", h.AmendByIdFactCommodityPricesHandler)

	return &FactCommodityPricesServer{
		Port:   port,
		Router: mux,
	}
}

func (s *FactCommodityPricesServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
