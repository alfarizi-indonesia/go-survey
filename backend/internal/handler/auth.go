package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 08.12.2026
/// Updated Desc : Update internal package import paths from survei-bi to go-survey
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename GetByIdAuthUsersHandler to ViewByIdAuthUsersHandler
func (h *AuthHandler) ViewByIdAuthUsersHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing User Id", http.StatusBadRequest)
		return
	}

	user, err := h.service.ViewByIdAuthUsers(id)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename GetAllAuthUsersHandler to ViewAllAuthUsersHandler
func (h *AuthHandler) ViewAllAuthUsersHandler(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.ViewAllAuthUsers()
	if err != nil {
		http.Error(w, "Failed to retrieve users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add InsertAuthUsersHandler to handle insert of AuthUser object
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Rename InsertAuthUsersHandler to CreateAuthUsersHandler
func (h *AuthHandler) CreateAuthUsersHandler(w http.ResponseWriter, r *http.Request) {
	var user model.AuthUser
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if user.UserName == "" || user.FullName == "" {
		http.Error(w, "Missing required fields: user_name and full_name", http.StatusBadRequest)
		return
	}

	createdUser, err := h.service.CreateAuthUsers(user)
	if err != nil {
		http.Error(w, "Failed to insert user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdUser); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add UpdateByIdAuthUsersHandler to handle update of AuthUser object by id
func (h *AuthHandler) UpdateByIdAuthUsersHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing User Id", http.StatusBadRequest)
		return
	}

	var user model.AuthUser
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if user.UserName == "" || user.FullName == "" {
		http.Error(w, "Missing required fields: user_name and full_name", http.StatusBadRequest)
		return
	}

	updatedUser, err := h.service.UpdateByIdAuthUsers(id, user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedUser); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 02.12.2026
/// Updated Desc : Add DeleteByIdAuthUsersHandler to handle soft-delete of AuthUser object by id
func (h *AuthHandler) DeleteByIdAuthUsersHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing User Id", http.StatusBadRequest)
		return
	}

	var user model.AuthUser
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedUser, err := h.service.DeleteByIdAuthUsers(id, user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedUser); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add AmendByIdAuthUsersHandler to handle amend of AuthUser object by id
func (h *AuthHandler) AmendByIdAuthUsersHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing User Id", http.StatusBadRequest)
		return
	}

	var user model.AuthUser
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedUser, err := h.service.AmendByIdAuthUsers(id, user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedUser); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
