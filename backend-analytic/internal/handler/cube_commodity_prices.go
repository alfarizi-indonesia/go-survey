package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeCommodityPricesHandler for HTTP endpoints of CubeCommodityPrice object (cube_commodity_prices)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type CubeCommodityPricesHandler struct {
	service *service.CubeCommodityPricesService
}

func NewCubeCommodityPricesHandler(service *service.CubeCommodityPricesService) *CubeCommodityPricesHandler {
	return &CubeCommodityPricesHandler{service: service}
}

func (h *CubeCommodityPricesHandler) ViewByIdCubeCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing CubeCommodityPrice Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdCubeCommodityPrices(id)
	if err != nil {
		http.Error(w, "CubeCommodityPrice not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeCommodityPricesHandler) ViewAllCubeCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllCubeCommodityPrices()
	if err != nil {
		http.Error(w, "Failed to retrieve cube_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeCommodityPricesHandler) CreateCubeCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	var item model.CubeCommodityPrice
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.MonthDateKey == 0 || item.YearMonth == 0 || item.RegionSK == 0 || item.CommoditySK == 0 {
		http.Error(w, "Missing required fields: month_date_key, year_month, region_sk, and commodity_sk", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateCubeCommodityPrices(item)
	if err != nil {
		http.Error(w, "Failed to create cube_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeCommodityPricesHandler) UpdateByIdCubeCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing CubeCommodityPrice Id", http.StatusBadRequest)
		return
	}

	var item model.CubeCommodityPrice
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdCubeCommodityPrices(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "CubeCommodityPrice not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update cube_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeCommodityPricesHandler) DeleteByIdCubeCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing CubeCommodityPrice Id", http.StatusBadRequest)
		return
	}

	var item model.CubeCommodityPrice
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdCubeCommodityPrices(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "CubeCommodityPrice not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete cube_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeCommodityPricesHandler) AmendByIdCubeCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing CubeCommodityPrice Id", http.StatusBadRequest)
		return
	}

	var item model.CubeCommodityPrice
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdCubeCommodityPrices(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "CubeCommodityPrice not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend cube_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
