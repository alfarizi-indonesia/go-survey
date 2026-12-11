package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create IncomesHandler for HTTP endpoints of Income object (ref_incomes)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type IncomesHandler struct {
	service *service.IncomesService
}

func NewIncomesHandler(service *service.IncomesService) *IncomesHandler {
	return &IncomesHandler{service: service}
}

func (h *IncomesHandler) ViewByIdIncomesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Income Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdIncomes(id)
	if err != nil {
		http.Error(w, "Income not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *IncomesHandler) ViewAllIncomesHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllIncomes()
	if err != nil {
		http.Error(w, "Failed to retrieve incomes", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *IncomesHandler) CreateIncomesHandler(w http.ResponseWriter, r *http.Request) {
	var item model.Income
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateIncomes(item)
	if err != nil {
		http.Error(w, "Failed to create income", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *IncomesHandler) UpdateByIdIncomesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Income Id", http.StatusBadRequest)
		return
	}

	var item model.Income
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.Name == "" {
		http.Error(w, "Missing required field: name", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdIncomes(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Income not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update income", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *IncomesHandler) DeleteByIdIncomesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Income Id", http.StatusBadRequest)
		return
	}

	var item model.Income
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	deletedItem, err := h.service.DeleteByIdIncomes(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Income not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete income", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *IncomesHandler) AmendByIdIncomesHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing Income Id", http.StatusBadRequest)
		return
	}

	var item model.Income
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}
	}

	amendedItem, err := h.service.AmendByIdIncomes(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Income not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend income", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
