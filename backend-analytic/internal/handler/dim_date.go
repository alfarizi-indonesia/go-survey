package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDateHandler for HTTP endpoints of DimDate object (dim_date)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type DimDateHandler struct {
	service *service.DimDateService
}

func NewDimDateHandler(service *service.DimDateService) *DimDateHandler {
	return &DimDateHandler{service: service}
}

func (h *DimDateHandler) ViewByIdDimDateHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimDate Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdDimDate(id)
	if err != nil {
		http.Error(w, "DimDate not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDateHandler) ViewAllDimDateHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllDimDate()
	if err != nil {
		http.Error(w, "Failed to retrieve dim_date", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDateHandler) CreateDimDateHandler(w http.ResponseWriter, r *http.Request) {
	var item model.DimDate
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.DateKey == 0 || item.DateFull == "" {
		http.Error(w, "Missing required fields: date_key and date_full", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateDimDate(item)
	if err != nil {
		http.Error(w, "Failed to create dim_date", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDateHandler) UpdateByIdDimDateHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimDate Id", http.StatusBadRequest)
		return
	}

	var item model.DimDate
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdDimDate(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimDate not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update dim_date", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDateHandler) DeleteByIdDimDateHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimDate Id", http.StatusBadRequest)
		return
	}

	deletedItem, err := h.service.DeleteByIdDimDate(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimDate not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete dim_date", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDateHandler) AmendByIdDimDateHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimDate Id", http.StatusBadRequest)
		return
	}

	var item model.DimDate
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdDimDate(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimDate not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend dim_date", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
