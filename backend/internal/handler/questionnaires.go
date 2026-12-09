package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create QuestionnairesHandler for HTTP endpoints of Questionnaire object
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type QuestionnairesHandler struct {
	service *service.QuestionnairesService
}

func NewQuestionnairesHandler(service *service.QuestionnairesService) *QuestionnairesHandler {
	return &QuestionnairesHandler{service: service}
}

func (h *QuestionnairesHandler) ViewByIdQuestionnairesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Questionnaire Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdQuestionnaires(id)
	if err != nil {
		http.Error(w, "Questionnaire not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *QuestionnairesHandler) ViewAllQuestionnairesHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllQuestionnaires()
	if err != nil {
		http.Error(w, "Failed to retrieve questionnaires", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *QuestionnairesHandler) CreateQuestionnairesHandler(w http.ResponseWriter, r *http.Request) {
	var item model.Questionnaire
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Subject == "" {
		http.Error(w, "Missing required field: subject", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateQuestionnaires(item)
	if err != nil {
		http.Error(w, "Failed to create questionnaire", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *QuestionnairesHandler) UpdateByIdQuestionnairesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Questionnaire Id", http.StatusBadRequest)
		return
	}

	var item model.Questionnaire
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Subject == "" {
		http.Error(w, "Missing required field: subject", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdQuestionnaires(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Questionnaire not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update questionnaire", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *QuestionnairesHandler) DeleteByIdQuestionnairesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Questionnaire Id", http.StatusBadRequest)
		return
	}

	var item model.Questionnaire
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdQuestionnaires(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Questionnaire not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete questionnaire", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *QuestionnairesHandler) AmendByIdQuestionnairesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Questionnaire Id", http.StatusBadRequest)
		return
	}

	var item model.Questionnaire
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdQuestionnaires(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Questionnaire not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend questionnaire", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
