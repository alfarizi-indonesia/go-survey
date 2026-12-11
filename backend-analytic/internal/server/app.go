package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create unified OLAP AppServer mounting all 10 survey-olap.db resource routers with CORS support
import (
	"database/sql"
	"net/http"
)

type AppServer struct {
	Port   string
	Router *http.ServeMux
}

func mountResource(root *http.ServeMux, prefix string, sub http.Handler) {
	root.Handle(prefix, sub)
	root.Handle(prefix+"/", sub)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func NewAppServer(port string, db *sql.DB) *AppServer {
	mux := http.NewServeMux()

	mountResource(mux, "/api/v1/dim-commodity", NewDimCommodityServer(port, db).Router)
	mountResource(mux, "/api/v1/dim-date", NewDimDateServer(port, db).Router)
	mountResource(mux, "/api/v1/dim-demographic", NewDimDemographicServer(port, db).Router)
	mountResource(mux, "/api/v1/dim-expense", NewDimExpenseServer(port, db).Router)
	mountResource(mux, "/api/v1/dim-region", NewDimRegionServer(port, db).Router)
	mountResource(mux, "/api/v1/dim-respondent", NewDimRespondentServer(port, db).Router)
	mountResource(mux, "/api/v1/fact-commodity-prices", NewFactCommodityPricesServer(port, db).Router)
	mountResource(mux, "/api/v1/fact-expense-transactions", NewFactExpenseTransactionsServer(port, db).Router)
	mountResource(mux, "/api/v1/cube-commodity-prices", NewCubeCommodityPricesServer(port, db).Router)
	mountResource(mux, "/api/v1/cube-expense-transactions", NewCubeExpenseTransactionsServer(port, db).Router)

	return &AppServer{
		Port:   port,
		Router: mux,
	}
}

func (s *AppServer) Start() error {
	return http.ListenAndServe(":"+s.Port, withCORS(s.Router))
}
