package server

import (
	"database/sql"
	"net/http"

	"survei-bi/internal/handler"
	"survei-bi/internal/repository"
	"survei-bi/internal/service"
)

type AuthServer struct {
	Port   string
	Router *http.ServeMux
}

func NewAuthServer(port string, db *sql.DB) *AuthServer {
	mux := http.NewServeMux()

	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authService)

	mux.HandleFunc("GET /api/v1/auth", authHandler.GetAllAuthUsersHandler)
	mux.HandleFunc("GET /api/v1/auth/{id}", authHandler.GetByIdAuthUsersHandler)

	return &AuthServer{
		Port:   port,
		Router: mux,
	}
}

func (s *AuthServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
