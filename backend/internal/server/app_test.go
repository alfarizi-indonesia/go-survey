package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Add TestAppServerRoutes unit test verifying unified AppServer endpoints across all 8 resources
import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "modernc.org/sqlite"
)

func TestAppServerRoutes(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	ddls := []string{
		`CREATE TABLE "auth_users" ("user_id" int NOT NULL, "user_name" text NOT NULL, "full_name" text NOT NULL, email TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, created_by TEXT, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_by TEXT, deleted_at TEXT, deleted_by TEXT, is_deleted INTEGER CHECK (is_deleted IN (0, 1)), CONSTRAINT "pk_user_id" PRIMARY KEY ("user_id" ASC)) WITHOUT ROWID, STRICT`,
		`CREATE TABLE "commodities" ("commodity_id" INTEGER PRIMARY KEY, "name" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "expenses" ("expense_id" INTEGER PRIMARY KEY, "name" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" TEXT, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "questionnaires" ("questionnaire_id" INTEGER PRIMARY KEY, "subject" TEXT, "description" TEXT, deleted_at TEXT, deleted_by TEXT, is_deleted INTEGER CHECK (is_deleted IN (0, 1)), "is_commodity" INTEGER, "is_expense" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "questions" ("question_id" INTEGER PRIMARY KEY, "questionnaire_id" INTEGER, "question" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER CHECK ("is_deleted" IN (0, 1)), "commodity_id" INTEGER, "expense_id" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "regions" ("region_id" INTEGER PRIMARY KEY, "name" TEXT, "deleted_at" TEXT, "deleted_by" TEXT, "is_deleted" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT)`,
		`CREATE TABLE "respondents" ("respondent_id" NUMERIC, "name" TEXT, "dob" TEXT, "address" TEXT, "phone" TEXT, "email" TEXT, deleted_at TEXT, deleted_by TEXT, is_deleted INTEGER CHECK (is_deleted IN (0, 1)), "gender" TEXT, "education" TEXT, "income" TEXT, "region_id" INTEGER, "created_at" TEXT, "created_by" TEXT, "updated_at" TEXT, "updated_by" TEXT, PRIMARY KEY ("respondent_id"))`,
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
		"/api/v1/auth",
		"/api/v1/commodities",
		"/api/v1/expenses",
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

	// Verify POST + GET/{id} + PUT/{id} + PATCH/{id} + DELETE/{id} through AppServer for /api/v1/respondents
	checks := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodPost, "/api/v1/respondents", `{"name":"Budi","gender":"M","created_by":"admin"}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/respondents/1", "", http.StatusOK},
		{http.MethodPut, "/api/v1/respondents/1", `{"name":"Budi Updated","gender":"M","updated_by":"editor"}`, http.StatusOK},
		{http.MethodPatch, "/api/v1/respondents/1", `{"name":"Budi Amended","gender":"M","updated_by":"amender"}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/respondents/1", `{"deleted_by":"deleter"}`, http.StatusOK},
	}
	for _, c := range checks {
		req := httptest.NewRequest(c.method, c.path, bytes.NewBufferString(c.body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Fatalf("%s %s: got %d, want %d (body=%s)", c.method, c.path, rec.Code, c.want, rec.Body.String())
		}
	}
}
