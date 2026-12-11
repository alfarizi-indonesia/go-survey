package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeExpenseTransactionsHandler for HTTP endpoints of CubeExpenseTransaction object (cube_expense_transactions)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type CubeExpenseTransactionsHandler struct {
	service *service.CubeExpenseTransactionsService
}

func NewCubeExpenseTransactionsHandler(service *service.CubeExpenseTransactionsService) *CubeExpenseTransactionsHandler {
	return &CubeExpenseTransactionsHandler{service: service}
}

func (h *CubeExpenseTransactionsHandler) ViewByIdCubeExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing CubeExpenseTransaction Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdCubeExpenseTransactions(id)
	if err != nil {
		http.Error(w, "CubeExpenseTransaction not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeExpenseTransactionsHandler) ViewAllCubeExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllCubeExpenseTransactions()
	if err != nil {
		http.Error(w, "Failed to retrieve cube_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeExpenseTransactionsHandler) CreateCubeExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	var item model.CubeExpenseTransaction
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.MonthDateKey == 0 || item.YearMonth == 0 || item.RegionSK == 0 || item.ExpenseSK == 0 || item.DemographicSK == 0 {
		http.Error(w, "Missing required fields: month_date_key, year_month, region_sk, expense_sk, and demographic_sk", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateCubeExpenseTransactions(item)
	if err != nil {
		http.Error(w, "Failed to create cube_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeExpenseTransactionsHandler) UpdateByIdCubeExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing CubeExpenseTransaction Id", http.StatusBadRequest)
		return
	}

	var item model.CubeExpenseTransaction
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdCubeExpenseTransactions(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "CubeExpenseTransaction not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update cube_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeExpenseTransactionsHandler) DeleteByIdCubeExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing CubeExpenseTransaction Id", http.StatusBadRequest)
		return
	}

	var item model.CubeExpenseTransaction
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdCubeExpenseTransactions(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "CubeExpenseTransaction not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete cube_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *CubeExpenseTransactionsHandler) AmendByIdCubeExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing CubeExpenseTransaction Id", http.StatusBadRequest)
		return
	}

	var item model.CubeExpenseTransaction
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdCubeExpenseTransactions(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "CubeExpenseTransaction not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend cube_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
