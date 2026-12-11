package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactCommodityPricesHandler for HTTP endpoints of FactCommodityPrice object (fact_commodity_prices)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type FactCommodityPricesHandler struct {
	service *service.FactCommodityPricesService
}

func NewFactCommodityPricesHandler(service *service.FactCommodityPricesService) *FactCommodityPricesHandler {
	return &FactCommodityPricesHandler{service: service}
}

func (h *FactCommodityPricesHandler) ViewByIdFactCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing FactCommodityPrice Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdFactCommodityPrices(id)
	if err != nil {
		http.Error(w, "FactCommodityPrice not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactCommodityPricesHandler) ViewAllFactCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllFactCommodityPrices()
	if err != nil {
		http.Error(w, "Failed to retrieve fact_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactCommodityPricesHandler) CreateFactCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	var item model.FactCommodityPrice
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.DateKey == 0 || item.ResponseID == 0 || item.CommoditySK == 0 {
		http.Error(w, "Missing required fields: date_key, response_id, and commodity_sk", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateFactCommodityPrices(item)
	if err != nil {
		http.Error(w, "Failed to create fact_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactCommodityPricesHandler) UpdateByIdFactCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing FactCommodityPrice Id", http.StatusBadRequest)
		return
	}

	var item model.FactCommodityPrice
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdFactCommodityPrices(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "FactCommodityPrice not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update fact_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactCommodityPricesHandler) DeleteByIdFactCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing FactCommodityPrice Id", http.StatusBadRequest)
		return
	}

	var item model.FactCommodityPrice
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdFactCommodityPrices(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "FactCommodityPrice not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete fact_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactCommodityPricesHandler) AmendByIdFactCommodityPricesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing FactCommodityPrice Id", http.StatusBadRequest)
		return
	}

	var item model.FactCommodityPrice
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdFactCommodityPrices(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "FactCommodityPrice not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend fact_commodity_prices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
