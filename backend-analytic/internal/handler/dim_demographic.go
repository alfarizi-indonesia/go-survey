package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDemographicHandler for HTTP endpoints of DimDemographic object (dim_demographic)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type DimDemographicHandler struct {
	service *service.DimDemographicService
}

func NewDimDemographicHandler(service *service.DimDemographicService) *DimDemographicHandler {
	return &DimDemographicHandler{service: service}
}

func (h *DimDemographicHandler) ViewByIdDimDemographicHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimDemographic Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdDimDemographic(id)
	if err != nil {
		http.Error(w, "DimDemographic not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDemographicHandler) ViewAllDimDemographicHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllDimDemographic()
	if err != nil {
		http.Error(w, "Failed to retrieve dim_demographic", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDemographicHandler) CreateDimDemographicHandler(w http.ResponseWriter, r *http.Request) {
	var item model.DimDemographic
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Gender == "" && item.EducationID == nil && item.IncomeID == nil {
		http.Error(w, "Missing demographic attributes", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateDimDemographic(item)
	if err != nil {
		http.Error(w, "Failed to create dim_demographic", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDemographicHandler) UpdateByIdDimDemographicHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimDemographic Id", http.StatusBadRequest)
		return
	}

	var item model.DimDemographic
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdDimDemographic(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimDemographic not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update dim_demographic", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDemographicHandler) DeleteByIdDimDemographicHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimDemographic Id", http.StatusBadRequest)
		return
	}

	deletedItem, err := h.service.DeleteByIdDimDemographic(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimDemographic not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete dim_demographic", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimDemographicHandler) AmendByIdDimDemographicHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimDemographic Id", http.StatusBadRequest)
		return
	}

	var item model.DimDemographic
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdDimDemographic(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimDemographic not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend dim_demographic", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
