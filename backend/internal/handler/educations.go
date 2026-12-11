package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create EducationsHandler for HTTP endpoints of Education object (ref_educations)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type EducationsHandler struct {
	service *service.EducationsService
}

func NewEducationsHandler(service *service.EducationsService) *EducationsHandler {
	return &EducationsHandler{service: service}
}

func (h *EducationsHandler) ViewByIdEducationsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Education Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdEducations(id)
	if err != nil {
		http.Error(w, "Education not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *EducationsHandler) ViewAllEducationsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllEducations()
	if err != nil {
		http.Error(w, "Failed to retrieve educations", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *EducationsHandler) CreateEducationsHandler(w http.ResponseWriter, r *http.Request) {
	var item model.Education
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateEducations(item)
	if err != nil {
		http.Error(w, "Failed to create education", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *EducationsHandler) UpdateByIdEducationsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Education Id", http.StatusBadRequest)
		return
	}

	var item model.Education
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdEducations(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Education not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update education", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *EducationsHandler) DeleteByIdEducationsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Education Id", http.StatusBadRequest)
		return
	}

	var item model.Education
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdEducations(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Education not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete education", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *EducationsHandler) AmendByIdEducationsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Education Id", http.StatusBadRequest)
		return
	}

	var item model.Education
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdEducations(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Education not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend education", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
