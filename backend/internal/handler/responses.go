package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create ResponsesHandler for HTTP endpoints of Response object
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type ResponsesHandler struct {
	service *service.ResponsesService
}

func NewResponsesHandler(service *service.ResponsesService) *ResponsesHandler {
	return &ResponsesHandler{service: service}
}

func (h *ResponsesHandler) ViewByIdResponsesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Response Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdResponses(id)
	if err != nil {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ResponsesHandler) ViewAllResponsesHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllResponses()
	if err != nil {
		http.Error(w, "Failed to retrieve responses", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ResponsesHandler) CreateResponsesHandler(w http.ResponseWriter, r *http.Request) {
	var item model.Response
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.RespondentID == 0 || item.QuestionID == 0 {
		http.Error(w, "Missing required fields: respondent_id and question_id", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateResponses(item)
	if err != nil {
		http.Error(w, "Failed to create response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ResponsesHandler) UpdateByIdResponsesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Response Id", http.StatusBadRequest)
		return
	}

	var item model.Response
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.RespondentID == 0 || item.QuestionID == 0 {
		http.Error(w, "Missing required fields: respondent_id and question_id", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdResponses(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Response not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ResponsesHandler) DeleteByIdResponsesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Response Id", http.StatusBadRequest)
		return
	}

	var item model.Response
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdResponses(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Response not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ResponsesHandler) AmendByIdResponsesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Response Id", http.StatusBadRequest)
		return
	}

	var item model.Response
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdResponses(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Response not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
