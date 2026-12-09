package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create ExpensesHandler for HTTP endpoints of Expense object
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type ExpensesHandler struct {
	service *service.ExpensesService
}

func NewExpensesHandler(service *service.ExpensesService) *ExpensesHandler {
	return &ExpensesHandler{service: service}
}

func (h *ExpensesHandler) ViewByIdExpensesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Expense Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdExpenses(id)
	if err != nil {
		http.Error(w, "Expense not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ExpensesHandler) ViewAllExpensesHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllExpenses()
	if err != nil {
		http.Error(w, "Failed to retrieve expenses", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ExpensesHandler) CreateExpensesHandler(w http.ResponseWriter, r *http.Request) {
	var item model.Expense
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateExpenses(item)
	if err != nil {
		http.Error(w, "Failed to create expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ExpensesHandler) UpdateByIdExpensesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Expense Id", http.StatusBadRequest)
		return
	}

	var item model.Expense
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdExpenses(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Expense not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ExpensesHandler) DeleteByIdExpensesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Expense Id", http.StatusBadRequest)
		return
	}

	var item model.Expense
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdExpenses(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Expense not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *ExpensesHandler) AmendByIdExpensesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Expense Id", http.StatusBadRequest)
		return
	}

	var item model.Expense
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdExpenses(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Expense not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend expense", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
