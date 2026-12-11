package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimCommodityHandler for HTTP endpoints of DimCommodity object (dim_commodity)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type DimCommodityHandler struct {
	service *service.DimCommodityService
}

func NewDimCommodityHandler(service *service.DimCommodityService) *DimCommodityHandler {
	return &DimCommodityHandler{service: service}
}

func (h *DimCommodityHandler) ViewByIdDimCommodityHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimCommodity Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdDimCommodity(id)
	if err != nil {
		http.Error(w, "DimCommodity not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimCommodityHandler) ViewAllDimCommodityHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllDimCommodity()
	if err != nil {
		http.Error(w, "Failed to retrieve dim_commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimCommodityHandler) CreateDimCommodityHandler(w http.ResponseWriter, r *http.Request) {
	var item model.DimCommodity
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.CommodityID == 0 {
		http.Error(w, "Missing required field: commodity_id", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateDimCommodity(item)
	if err != nil {
		http.Error(w, "Failed to create dim_commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimCommodityHandler) UpdateByIdDimCommodityHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimCommodity Id", http.StatusBadRequest)
		return
	}

	var item model.DimCommodity
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdDimCommodity(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimCommodity not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update dim_commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimCommodityHandler) DeleteByIdDimCommodityHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimCommodity Id", http.StatusBadRequest)
		return
	}

	var item model.DimCommodity
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdDimCommodity(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimCommodity not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete dim_commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimCommodityHandler) AmendByIdDimCommodityHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimCommodity Id", http.StatusBadRequest)
		return
	}

	var item model.DimCommodity
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdDimCommodity(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimCommodity not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend dim_commodity", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
