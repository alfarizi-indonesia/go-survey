package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create unified AppServer mounting all 8 resource routers (auth, commodities, expenses, questionnaires, questions, regions, respondents, responses) with CORS support
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Mount /api/v1/educations and /api/v1/incomes routers on AppServer
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Mount /api/v1/audit-logs router on AppServer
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

	mountResource(mux, "/api/v1/audit-logs", NewAuditLogsServer(port, db).Router)
	mountResource(mux, "/api/v1/auth", NewAuthServer(port, db).Router)
	mountResource(mux, "/api/v1/commodities", NewCommoditiesServer(port, db).Router)
	mountResource(mux, "/api/v1/educations", NewEducationsServer(port, db).Router)
	mountResource(mux, "/api/v1/expenses", NewExpensesServer(port, db).Router)
	mountResource(mux, "/api/v1/incomes", NewIncomesServer(port, db).Router)
	mountResource(mux, "/api/v1/questionnaires", NewQuestionnairesServer(port, db).Router)
	mountResource(mux, "/api/v1/questions", NewQuestionsServer(port, db).Router)
	mountResource(mux, "/api/v1/regions", NewRegionsServer(port, db).Router)
	mountResource(mux, "/api/v1/respondents", NewRespondentsServer(port, db).Router)
	mountResource(mux, "/api/v1/responses", NewResponsesServer(port, db).Router)

	return &AppServer{
		Port:   port,
		Router: mux,
	}
}

func (s *AppServer) Start() error {
	return http.ListenAndServe(":"+s.Port, withCORS(s.Router))
}
