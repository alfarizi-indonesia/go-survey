package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create RespondentsHandler for HTTP endpoints of Respondent object
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type RespondentsHandler struct {
	service *service.RespondentsService
}

func NewRespondentsHandler(service *service.RespondentsService) *RespondentsHandler {
	return &RespondentsHandler{service: service}
}

func (h *RespondentsHandler) ViewByIdRespondentsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Respondent Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdRespondents(id)
	if err != nil {
		http.Error(w, "Respondent not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *RespondentsHandler) ViewAllRespondentsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllRespondents()
	if err != nil {
		http.Error(w, "Failed to retrieve respondents", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *RespondentsHandler) CreateRespondentsHandler(w http.ResponseWriter, r *http.Request) {
	var item model.Respondent
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateRespondents(item)
	if err != nil {
		http.Error(w, "Failed to create respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *RespondentsHandler) UpdateByIdRespondentsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Respondent Id", http.StatusBadRequest)
		return
	}

	var item model.Respondent
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdRespondents(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Respondent not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *RespondentsHandler) DeleteByIdRespondentsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Respondent Id", http.StatusBadRequest)
		return
	}

	var item model.Respondent
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdRespondents(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Respondent not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *RespondentsHandler) AmendByIdRespondentsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Respondent Id", http.StatusBadRequest)
		return
	}

	var item model.Respondent
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdRespondents(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Respondent not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
