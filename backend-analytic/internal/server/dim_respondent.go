package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRespondentServer registering CRUD and amend HTTP routes for dim_respondent
import (
	"database/sql"
	"net/http"

	"go-survey-analytic/internal/handler"
	"go-survey-analytic/internal/repository"
	"go-survey-analytic/internal/service"
)

type DimRespondentServer struct {
	Port   string
	Router *http.ServeMux
}

func NewDimRespondentServer(port string, db *sql.DB) *DimRespondentServer {
	mux := http.NewServeMux()

	repo := repository.NewDimRespondentRepository(db)
	svc := service.NewDimRespondentService(repo)
	h := handler.NewDimRespondentHandler(svc)

	mux.HandleFunc("GET /api/v1/dim-respondent", h.ViewAllDimRespondentHandler)
	mux.HandleFunc("GET /api/v1/dim-respondent/{id}", h.ViewByIdDimRespondentHandler)
	mux.HandleFunc("POST /api/v1/dim-respondent", h.CreateDimRespondentHandler)
	mux.HandleFunc("PUT /api/v1/dim-respondent/{id}", h.UpdateByIdDimRespondentHandler)
	mux.HandleFunc("DELETE /api/v1/dim-respondent/{id}", h.DeleteByIdDimRespondentHandler)
	mux.HandleFunc("PATCH /api/v1/dim-respondent/{id}", h.AmendByIdDimRespondentHandler)

	return &DimRespondentServer{
		Port:   port,
		Router: mux,
	}
}

func (s *DimRespondentServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
