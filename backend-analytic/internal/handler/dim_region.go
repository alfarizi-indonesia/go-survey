package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRegionHandler for HTTP endpoints of DimRegion object (dim_region)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type DimRegionHandler struct {
	service *service.DimRegionService
}

func NewDimRegionHandler(service *service.DimRegionService) *DimRegionHandler {
	return &DimRegionHandler{service: service}
}

func (h *DimRegionHandler) ViewByIdDimRegionHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimRegion Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdDimRegion(id)
	if err != nil {
		http.Error(w, "DimRegion not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRegionHandler) ViewAllDimRegionHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllDimRegion()
	if err != nil {
		http.Error(w, "Failed to retrieve dim_region", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRegionHandler) CreateDimRegionHandler(w http.ResponseWriter, r *http.Request) {
	var item model.DimRegion
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.RegionID == 0 {
		http.Error(w, "Missing required field: region_id", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateDimRegion(item)
	if err != nil {
		http.Error(w, "Failed to create dim_region", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRegionHandler) UpdateByIdDimRegionHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimRegion Id", http.StatusBadRequest)
		return
	}

	var item model.DimRegion
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdDimRegion(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimRegion not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update dim_region", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRegionHandler) DeleteByIdDimRegionHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimRegion Id", http.StatusBadRequest)
		return
	}

	var item model.DimRegion
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdDimRegion(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimRegion not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete dim_region", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimRegionHandler) AmendByIdDimRegionHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimRegion Id", http.StatusBadRequest)
		return
	}

	var item model.DimRegion
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdDimRegion(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimRegion not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend dim_region", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
