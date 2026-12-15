package handler

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Create AuditLogsHandler for HTTP endpoints of AuditLog object (audit_logs)
import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"go-survey/internal/model"
	"go-survey/internal/service"
)

type AuditLogsHandler struct {
	service *service.AuditLogsService
}

func NewAuditLogsHandler(service *service.AuditLogsService) *AuditLogsHandler {
	return &AuditLogsHandler{service: service}
}

func (h *AuditLogsHandler) ViewByIdAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing AuditLog Id", http.StatusBadRequest)
		return
	}

	item, err := h.service.ViewByIdAuditLogs(id)
	if err != nil {
		http.Error(w, "AuditLog not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *AuditLogsHandler) ViewAllAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ViewAllAuditLogs()
	if err != nil {
		http.Error(w, "Failed to retrieve audit_logs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *AuditLogsHandler) CreateAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	var item model.AuditLog
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.TableName == "" || item.RecordID == 0 || item.ActionID == 0 {
		http.Error(w, "Missing required fields: table_name, record_id, and action_id", http.StatusBadRequest)
		return
	}

	createdItem, err := h.service.CreateAuditLogs(item)
	if err != nil {
		http.Error(w, "Failed to create audit_log", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *AuditLogsHandler) UpdateByIdAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing AuditLog Id", http.StatusBadRequest)
		return
	}

	var item model.AuditLog
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.TableName == "" || item.RecordID == 0 || item.ActionID == 0 {
		http.Error(w, "Missing required fields: table_name, record_id, and action_id", http.StatusBadRequest)
		return
	}

	updatedItem, err := h.service.UpdateByIdAuditLogs(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "AuditLog not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update audit_log", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *AuditLogsHandler) DeleteByIdAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing AuditLog Id", http.StatusBadRequest)
		return
	}

	deletedItem, err := h.service.DeleteByIdAuditLogs(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "AuditLog not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete audit_log", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(deletedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *AuditLogsHandler) AmendByIdAuditLogsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Missing AuditLog Id", http.StatusBadRequest)
		return
	}

	var item model.AuditLog
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if item.TableName == "" || item.RecordID == 0 || item.ActionID == 0 {
		http.Error(w, "Missing required fields: table_name, record_id, and action_id", http.StatusBadRequest)
		return
	}

	amendedItem, err := h.service.AmendByIdAuditLogs(id, item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "AuditLog not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to amend audit_log", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(amendedItem); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
