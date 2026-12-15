package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add TestAppServerRoutes unit test verifying unified AppServer endpoints across all 8 resources
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Extend TestAppServerRoutes to cover /api/v1/educations, /api/v1/incomes, and updated respondents (education_id, income_id)
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Extend TestAppServerRoutes to cover /api/v1/audit-logs and verify automatic audit_logs trailing records on Create, Update, Amend, and Delete
import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-survey/internal/model"

	_ "modernc.org/sqlite"
)

func TestAppServerRoutes(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	ddls := []string{
		`CREATE TABLE audit_logs (
			audit_id        INTEGER PRIMARY KEY AUTOINCREMENT,
			table_name      TEXT NOT NULL,
			record_id       INTEGER NOT NULL,
			action_id       INTEGER NOT NULL CHECK (action_id IN (2, 3, 4, 5)),
			action_reason   TEXT,
			old_values      TEXT,
			new_values      TEXT,
			changed_columns TEXT,
			updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
			updated_by      TEXT NOT NULL,
			olap_synced     INTEGER NOT NULL DEFAULT 0 CHECK (olap_synced IN (0, 1)),
			CONSTRAINT chk_amend_reason_required CHECK (
				action_id <> 5 OR (action_reason IS NOT NULL AND trim(action_reason) <> '')
			)
		) STRICT`,
		`CREATE TABLE "auth_users" ("user_id" int NOT NULL, "user_name" text NOT NULL, "full_name" text NOT NULL, email TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, created_by TEXT, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_by TEXT, deleted_at TEXT, deleted_by TEXT, is_deleted INTEGER CHECK (is_deleted IN (0, 1)), CONSTRAINT "pk_user_id" PRIMARY KEY ("user_id" ASC)) WITHOUT ROWID, STRICT`,
		`CREATE TABLE "commodities" ("commodity_id" INTEGER PRIMARY KEY, "name" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "ref_educations" ("education_id" INTEGER PRIMARY KEY, "name" TEXT, "description" TEXT, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER CHECK ("is_deleted" IN (0, 1)))`,
		`CREATE TABLE "expenses" ("expense_id" INTEGER PRIMARY KEY, "name" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" TEXT, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "ref_incomes" ("income_id" INTEGER PRIMARY KEY, "name" TEXT, "description" TEXT, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER CHECK ("is_deleted" IN (0, 1)))`,
		`CREATE TABLE "questionnaires" ("questionnaire_id" INTEGER PRIMARY KEY, "subject" TEXT, "description" TEXT, deleted_at TEXT, deleted_by TEXT, is_deleted INTEGER CHECK (is_deleted IN (0, 1)), "is_commodity" INTEGER, "is_expense" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "questions" ("question_id" INTEGER PRIMARY KEY, "questionnaire_id" INTEGER, "question" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER CHECK ("is_deleted" IN (0, 1)), "commodity_id" INTEGER, "expense_id" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "regions" ("region_id" INTEGER PRIMARY KEY, "name" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "respondents" ("respondent_id" NUMERIC, "name" TEXT, "dob" TEXT, "address" TEXT, "phone" TEXT, "email" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER CHECK ("is_deleted" IN (0, 1)), "gender" TEXT, "education_id" INTEGER, "income_id" INTEGER, "region_id" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT, PRIMARY KEY ("respondent_id"))`,
		`CREATE TABLE "responses" ("respon_id" NUMERIC, "respondent_id" NUMERIC, "question_id" NUMERIC, "answer" TEXT, deleted_at TEXT, deleted_by TEXT, is_deleted INTEGER CHECK (is_deleted IN (0, 1)), "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT, PRIMARY KEY ("respon_id", "respondent_id", "question_id"))`,
	}
	for _, ddl := range ddls {
		if _, err := db.Exec(ddl); err != nil {
			t.Fatalf("ddl err: %v", err)
		}
	}

	app := NewAppServer("8080", db)
	h := withCORS(app.Router)

	for _, path := range []string{
		"/api/v1/audit-logs",
		"/api/v1/auth",
		"/api/v1/commodities",
		"/api/v1/educations",
		"/api/v1/expenses",
		"/api/v1/incomes",
		"/api/v1/questionnaires",
		"/api/v1/questions",
		"/api/v1/regions",
		"/api/v1/respondents",
		"/api/v1/responses",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: got %d, want 200 (body=%s)", path, rec.Code, rec.Body.String())
		}
	}

	checks := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		// Educations full lifecycle
		{http.MethodPost, "/api/v1/educations", `{"name":"S1","description":"Sarjana","created_by":"admin"}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/educations/1", "", http.StatusOK},
		{http.MethodPut, "/api/v1/educations/1", `{"name":"S1/D4","description":"Sarjana/Diploma 4","updated_by":"editor"}`, http.StatusOK},
		{http.MethodPatch, "/api/v1/educations/1", `{"name":"S1","description":"Amended","updated_by":"amender"}`, http.StatusOK},
		// Incomes full lifecycle
		{http.MethodPost, "/api/v1/incomes", `{"name":"5-10jt","description":"Menengah","created_by":"admin"}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/incomes/1", "", http.StatusOK},
		{http.MethodPut, "/api/v1/incomes/1", `{"name":"5-10 Juta","description":"Menengah Updated","updated_by":"editor"}`, http.StatusOK},
		{http.MethodPatch, "/api/v1/incomes/1", `{"name":"5-10 Juta","description":"Amended","updated_by":"amender"}`, http.StatusOK},
		// Respondents using education_id & income_id
		{http.MethodPost, "/api/v1/respondents", `{"name":"Budi","gender":"M","education_id":1,"income_id":1,"created_by":"admin"}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/respondents/1", "", http.StatusOK},
		{http.MethodPut, "/api/v1/respondents/1", `{"name":"Budi Updated","gender":"M","education_id":1,"income_id":1,"updated_by":"editor"}`, http.StatusOK},
		{http.MethodPatch, "/api/v1/respondents/1", `{"name":"Budi Amended","gender":"M","education_id":1,"income_id":1,"updated_by":"amender"}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/respondents/1", `{"deleted_by":"deleter"}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/educations/1", `{"deleted_by":"deleter"}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/incomes/1", `{"deleted_by":"deleter"}`, http.StatusOK},
	}
	for _, c := range checks {
		req := httptest.NewRequest(c.method, c.path, bytes.NewBufferString(c.body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Fatalf("%s %s: got %d, want %d (body=%s)", c.method, c.path, rec.Code, c.want, rec.Body.String())
		}
	}

	// Verify automatic trailing records were written to audit_logs (12 mutating checks: 3 Create, 3 Update, 3 Amend, 3 Delete)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/audit-logs: got %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}

	var logs []model.AuditLog
	if err := json.Unmarshal(rec.Body.Bytes(), &logs); err != nil {
		t.Fatalf("unmarshal audit_logs: %v", err)
	}
	if len(logs) != 12 {
		t.Fatalf("expected 12 audit_logs entries, got %d", len(logs))
	}

	// Verify GET by ID works
	reqByID := httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs/1", nil)
	recByID := httptest.NewRecorder()
	h.ServeHTTP(recByID, reqByID)
	if recByID.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/audit-logs/1: got %d, want 200 (body=%s)", recByID.Code, recByID.Body.String())
	}

	actionCounts := map[int]int{}
	for _, entry := range logs {
		actionCounts[entry.ActionID]++
		if entry.NewValues == nil || *entry.NewValues == "" {
			t.Fatalf("audit_id=%d missing new_values", entry.AuditID)
		}
		if entry.ActionID == 2 && entry.OldValues != nil {
			t.Fatalf("audit_id=%d Create should have nil old_values", entry.AuditID)
		}
		if entry.ActionID != 2 && (entry.OldValues == nil || entry.ChangedColumns == nil) {
			t.Fatalf("audit_id=%d action_id=%d missing old_values or changed_columns", entry.AuditID, entry.ActionID)
		}
		if entry.ActionID == 5 && (entry.ActionReason == nil || *entry.ActionReason == "") {
			t.Fatalf("audit_id=%d Amend missing action_reason", entry.AuditID)
		}
	}
	for _, actionID := range []int{2, 3, 4, 5} {
		if actionCounts[actionID] != 3 {
			t.Fatalf("action_id=%d count: got %d, want 3", actionID, actionCounts[actionID])
		}
	}
}
