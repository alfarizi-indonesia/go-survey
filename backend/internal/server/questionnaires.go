package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create QuestionnairesServer registering CRUD, soft-delete, and amend HTTP routes for questionnaires
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type QuestionnairesServer struct {
	Port   string
	Router *http.ServeMux
}

func NewQuestionnairesServer(port string, db *sql.DB) *QuestionnairesServer {
	mux := http.NewServeMux()

	repo := repository.NewQuestionnairesRepository(db)
	svc := service.NewQuestionnairesService(repo)
	h := handler.NewQuestionnairesHandler(svc)

	mux.HandleFunc("GET /api/v1/questionnaires", h.ViewAllQuestionnairesHandler)
	mux.HandleFunc("GET /api/v1/questionnaires/{id}", h.ViewByIdQuestionnairesHandler)
	mux.HandleFunc("POST /api/v1/questionnaires", h.CreateQuestionnairesHandler)
	mux.HandleFunc("PUT /api/v1/questionnaires/{id}", h.UpdateByIdQuestionnairesHandler)
	mux.HandleFunc("DELETE /api/v1/questionnaires/{id}", h.DeleteByIdQuestionnairesHandler)
	mux.HandleFunc("PATCH /api/v1/questionnaires/{id}", h.AmendByIdQuestionnairesHandler)

	return &QuestionnairesServer{
		Port:   port,
		Router: mux,
	}
}

func (s *QuestionnairesServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
