package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimExpenseHandler for HTTP endpoints of DimExpense object (dim_expense)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey-analytic/internal/model"
	"go-survey-analytic/internal/service"
)

type DimExpenseHandler struct {
	service *service.DimExpenseService
}

func NewDimExpenseHandler(service *service.DimExpenseService) *DimExpenseHandler {
	return &DimExpenseHandler{service: service}
}

func (h *DimExpenseHandler) ViewByIdDimExpenseHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimExpense Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdDimExpense(id)
	if err != nil {
		http.Error(w, "DimExpense not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimExpenseHandler) ViewAllDimExpenseHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllDimExpense()
	if err != nil {
		http.Error(w, "Failed to retrieve dim_expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimExpenseHandler) CreateDimExpenseHandler(w http.ResponseWriter, r *http.Request) {
	var item model.DimExpense
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.ExpenseID == 0 {
		http.Error(w, "Missing required field: expense_id", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateDimExpense(item)
	if err != nil {
		http.Error(w, "Failed to create dim_expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimExpenseHandler) UpdateByIdDimExpenseHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimExpense Id", http.StatusBadRequest)
		return
	}

	var item model.DimExpense
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdDimExpense(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimExpense not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update dim_expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimExpenseHandler) DeleteByIdDimExpenseHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimExpense Id", http.StatusBadRequest)
		return
	}

	var item model.DimExpense
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdDimExpense(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimExpense not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete dim_expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *DimExpenseHandler) AmendByIdDimExpenseHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing DimExpense Id", http.StatusBadRequest)
		return
	}

	var item model.DimExpense
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdDimExpense(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "DimExpense not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend dim_expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
