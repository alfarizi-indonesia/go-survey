package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactExpenseTransactionsHandler for HTTP endpoints of FactExpenseTransaction object (fact_expense_transactions)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type FactExpenseTransactionsHandler struct {
	service *service.FactExpenseTransactionsService
}

func NewFactExpenseTransactionsHandler(service *service.FactExpenseTransactionsService) *FactExpenseTransactionsHandler {
	return &FactExpenseTransactionsHandler{service: service}
}

func (h *FactExpenseTransactionsHandler) ViewByIdFactExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing FactExpenseTransaction Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdFactExpenseTransactions(id)
	if err != nil {
		http.Error(w, "FactExpenseTransaction not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactExpenseTransactionsHandler) ViewAllFactExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllFactExpenseTransactions()
	if err != nil {
		http.Error(w, "Failed to retrieve fact_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactExpenseTransactionsHandler) CreateFactExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	var item model.FactExpenseTransaction
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.DateKey == 0 || item.ResponseID == 0 || item.ExpenseSK == 0 {
		http.Error(w, "Missing required fields: date_key, response_id, and expense_sk", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateFactExpenseTransactions(item)
	if err != nil {
		http.Error(w, "Failed to create fact_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactExpenseTransactionsHandler) UpdateByIdFactExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing FactExpenseTransaction Id", http.StatusBadRequest)
		return
	}

	var item model.FactExpenseTransaction
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdFactExpenseTransactions(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "FactExpenseTransaction not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update fact_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactExpenseTransactionsHandler) DeleteByIdFactExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing FactExpenseTransaction Id", http.StatusBadRequest)
		return
	}

	var item model.FactExpenseTransaction
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdFactExpenseTransactions(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "FactExpenseTransaction not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete fact_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *FactExpenseTransactionsHandler) AmendByIdFactExpenseTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing FactExpenseTransaction Id", http.StatusBadRequest)
		return
	}

	var item model.FactExpenseTransaction
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdFactExpenseTransactions(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "FactExpenseTransaction not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend fact_expense_transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
