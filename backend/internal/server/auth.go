package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 08.12.2026
/// Updated Desc : Update internal package import paths from survei-bi to go-survey
import (
	"database/sql"
	"net/http"

	"go-survey/internal/handler"
	"go-survey/internal/repository"
	"go-survey/internal/service"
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

	mux.HandleFunc("GET /api/v1/auth", authHandler.ViewAllAuthUsersHandler)
	mux.HandleFunc("GET /api/v1/auth/{id}", authHandler.ViewByIdAuthUsersHandler)
	/// Updated By : alfarizi.indonesia@gmail.com
	/// Updated Date : 02.12.2026
	/// Updated Desc : Add POST, PUT, and DELETE endpoints for auth_users CRUD operations
	/// Updated By : alfarizi.indonesia@gmail.com
	/// Updated Date : 09.12.2026
	/// Updated Desc : Update handler names (View/Create) and register PATCH endpoint for AmendByIdAuthUsersHandler
	mux.HandleFunc("POST /api/v1/auth", authHandler.CreateAuthUsersHandler)
	mux.HandleFunc("PUT /api/v1/auth/{id}", authHandler.UpdateByIdAuthUsersHandler)
	mux.HandleFunc("DELETE /api/v1/auth/{id}", authHandler.DeleteByIdAuthUsersHandler)
	mux.HandleFunc("PATCH /api/v1/auth/{id}", authHandler.AmendByIdAuthUsersHandler)

	return &AuthServer{
		Port:   port,
		Router: mux,
	}
}

func (s *AuthServer) Start() error {
	return http.ListenAndServe(":"+s.Port, s.Router)
}
