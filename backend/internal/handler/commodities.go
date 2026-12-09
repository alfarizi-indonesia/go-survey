package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create CommoditiesHandler for HTTP endpoints of Commodity object
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type CommoditiesHandler struct {
	service *service.CommoditiesService
}

func NewCommoditiesHandler(service *service.CommoditiesService) *CommoditiesHandler {
	return &CommoditiesHandler{service: service}
}

func (h *CommoditiesHandler) ViewByIdCommoditiesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Commodity Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdCommodities(id)
	if err != nil {
		http.Error(w, "Commodity not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CommoditiesHandler) ViewAllCommoditiesHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllCommodities()
	if err != nil {
		http.Error(w, "Failed to retrieve commodities", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CommoditiesHandler) CreateCommoditiesHandler(w http.ResponseWriter, r *http.Request) {
	var item model.Commodity
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateCommodities(item)
	if err != nil {
		http.Error(w, "Failed to create commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CommoditiesHandler) UpdateByIdCommoditiesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Commodity Id", http.StatusBadRequest)
		return
	}

	var item model.Commodity
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdCommodities(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Commodity not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CommoditiesHandler) DeleteByIdCommoditiesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Commodity Id", http.StatusBadRequest)
		return
	}

	var item model.Commodity
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdCommodities(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Commodity not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CommoditiesHandler) AmendByIdCommoditiesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Commodity Id", http.StatusBadRequest)
		return
	}

	var item model.Commodity
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdCommodities(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Commodity not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
