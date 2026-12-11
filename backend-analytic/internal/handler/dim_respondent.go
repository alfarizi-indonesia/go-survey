package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRespondentHandler for HTTP endpoints of DimRespondent object (dim_respondent)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type DimRespondentHandler struct {
	service *service.DimRespondentService
}

func NewDimRespondentHandler(service *service.DimRespondentService) *DimRespondentHandler {
	return &DimRespondentHandler{service: service}
}

func (h *DimRespondentHandler) ViewByIdDimRespondentHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimRespondent Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdDimRespondent(id)
	if err != nil {
		http.Error(w, "DimRespondent not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRespondentHandler) ViewAllDimRespondentHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllDimRespondent()
	if err != nil {
		http.Error(w, "Failed to retrieve dim_respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRespondentHandler) CreateDimRespondentHandler(w http.ResponseWriter, r *http.Request) {
	var item model.DimRespondent
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.RespondentID == 0 {
		http.Error(w, "Missing required field: respondent_id", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateDimRespondent(item)
	if err != nil {
		http.Error(w, "Failed to create dim_respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRespondentHandler) UpdateByIdDimRespondentHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimRespondent Id", http.StatusBadRequest)
		return
	}

	var item model.DimRespondent
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdDimRespondent(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimRespondent not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update dim_respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRespondentHandler) DeleteByIdDimRespondentHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimRespondent Id", http.StatusBadRequest)
		return
	}

	var item model.DimRespondent
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdDimRespondent(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimRespondent not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete dim_respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRespondentHandler) AmendByIdDimRespondentHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimRespondent Id", http.StatusBadRequest)
		return
	}

	var item model.DimRespondent
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdDimRespondent(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimRespondent not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend dim_respondent", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
