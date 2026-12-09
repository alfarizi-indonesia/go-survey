package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create QuestionsServer registering CRUD, soft-delete, and amend HTTP routes for questions
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
)

type QuestionsServer struct {
	Port   string
	Router *http.ServeMux
}

func NewQuestionsServer(port string, db *sql.DB) *QuestionsServer {
	mux := http.NewServeMux()

	repo := repository.NewQuestionsRepository(db)
	svc := service.NewQuestionsService(repo)
	h := handler.NewQuestionsHandler(svc)

	mux.HandleFunc("GET /api/v1/questions", h.ViewAllQuestionsHandler)
	mux.HandleFunc("GET /api/v1/questions/{id}", h.ViewByIdQuestionsHandler)
	mux.HandleFunc("POST /api/v1/questions", h.CreateQuestionsHandler)
	mux.HandleFunc("PUT /api/v1/questions/{id}", h.UpdateByIdQuestionsHandler)
	mux.HandleFunc("DELETE /api/v1/questions/{id}", h.DeleteByIdQuestionsHandler)
	mux.HandleFunc("PATCH /api/v1/questions/{id}", h.AmendByIdQuestionsHandler)

	return &QuestionsServer{
		Port:   port,
		Router: mux,
	}
}

func (s *QuestionsServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
