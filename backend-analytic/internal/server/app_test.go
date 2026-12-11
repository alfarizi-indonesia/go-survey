package server

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add TestAnalyticAppServerRoutes unit test verifying all 10 OLAP endpoints and CRUD lifecycles
import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "modernc.org/sqlite"
)

func TestAnalyticAppServerRoutes(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	ddls := []string{
		`CREATE TABLE "dim_commodity" ("commodity_sk" INTEGER PRIMARY KEY, "commodity_id" INTEGER NOT NULL, "commodity_name" TEXT, "effective_from" TEXT, "effective_to" TEXT, "is_current" INTEGER NOT NULL DEFAULT 1 CHECK ("is_current" IN (0, 1)))`,
		`CREATE TABLE "dim_date" ("date_key" INTEGER PRIMARY KEY, "date_full" TEXT NOT NULL, "day" INTEGER NOT NULL, "month" INTEGER NOT NULL, "month_name" TEXT, "quarter" INTEGER NOT NULL, "year" INTEGER NOT NULL)`,
		`CREATE TABLE "dim_demographic" ("demographic_sk" INTEGER PRIMARY KEY, "gender" TEXT, "education_id" INTEGER, "education_name" TEXT, "income_id" INTEGER, "income_name" TEXT)`,
		`CREATE TABLE "dim_expense" ("expense_sk" INTEGER PRIMARY KEY, "expense_id" INTEGER NOT NULL, "expense_name" TEXT, "effective_from" TEXT, "effective_to" TEXT, "is_current" INTEGER NOT NULL DEFAULT 1 CHECK ("is_current" IN (0, 1)))`,
		`CREATE TABLE "dim_region" ("region_sk" INTEGER PRIMARY KEY, "region_id" INTEGER NOT NULL, "region_name" TEXT, "effective_from" TEXT, "effective_to" TEXT, "is_current" INTEGER NOT NULL DEFAULT 1 CHECK ("is_current" IN (0, 1)))`,
		`CREATE TABLE "dim_respondent" ("respondent_sk" INTEGER PRIMARY KEY, "respondent_id" INTEGER NOT NULL, "respondent_name" TEXT, "demographic_sk" INTEGER, "effective_from" TEXT, "effective_to" TEXT, "is_current" INTEGER NOT NULL DEFAULT 1 CHECK ("is_current" IN (0, 1)))`,
		`CREATE TABLE "fact_commodity_prices" ("date_key" INTEGER NOT NULL, "response_id" INTEGER NOT NULL, "commodity_sk" INTEGER NOT NULL, "respondent_sk" INTEGER NOT NULL, "region_sk" INTEGER NOT NULL, "price" REAL, "response_count" INTEGER NOT NULL DEFAULT 1, PRIMARY KEY ("response_id", "commodity_sk"))`,
		`CREATE TABLE "fact_expense_transactions" ("date_key" INTEGER NOT NULL, "response_id" INTEGER NOT NULL, "expense_sk" INTEGER NOT NULL, "respondent_sk" INTEGER NOT NULL, "region_sk" INTEGER NOT NULL, "amount" REAL, "response_count" INTEGER NOT NULL DEFAULT 1, PRIMARY KEY ("response_id", "expense_sk"))`,
		`CREATE TABLE "cube_commodity_prices" ("month_date_key" INTEGER NOT NULL, "year_month" INTEGER NOT NULL, "region_sk" INTEGER NOT NULL, "region_name" TEXT, "commodity_sk" INTEGER NOT NULL, "commodity_name" TEXT, "avg_price" REAL, "min_price" REAL, "max_price" REAL, "response_total" INTEGER NOT NULL DEFAULT 0, PRIMARY KEY ("year_month", "region_sk", "commodity_sk"))`,
		`CREATE TABLE "cube_expense_transactions" ("month_date_key" INTEGER NOT NULL, "year_month" INTEGER NOT NULL, "region_sk" INTEGER NOT NULL, "region_name" TEXT, "expense_sk" INTEGER NOT NULL, "expense_name" TEXT, "demographic_sk" INTEGER NOT NULL, "gender" TEXT, "education_name" TEXT, "income_name" TEXT, "avg_amount" REAL, "min_amount" REAL, "max_amount" REAL, "response_total" INTEGER NOT NULL DEFAULT 0, PRIMARY KEY ("year_month", "region_sk", "expense_sk", "demographic_sk"))`,
	}
	for _, ddl := range ddls {
		if _, err := db.Exec(ddl); err != nil {
			t.Fatalf("ddl err: %v", err)
		}
	}

	app := NewAppServer("8081", db)
	h := withCORS(app.Router)

	// Verify GET all across all 10 OLAP endpoints
	for _, path := range []string{
		"/api/v1/dim-commodity",
		"/api/v1/dim-date",
		"/api/v1/dim-demographic",
		"/api/v1/dim-expense",
		"/api/v1/dim-region",
		"/api/v1/dim-respondent",
		"/api/v1/fact-commodity-prices",
		"/api/v1/fact-expense-transactions",
		"/api/v1/cube-commodity-prices",
		"/api/v1/cube-expense-transactions",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: got %d, want 200 (body=%s)", path, rec.Code, rec.Body.String())
		}
	}

	// Verify full CRUD/amend/delete across dimensions, facts, and cubes
	checks := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		// Dimensions
		{http.MethodPost, "/api/v1/dim-date", `{"date_key":20261201,"date_full":"2026-12-01","day":1,"month":12,"month_name":"December","quarter":4,"year":2026}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/dim-date/20261201", "", http.StatusOK},
		{http.MethodPost, "/api/v1/dim-commodity", `{"commodity_id":1,"commodity_name":"Beras"}`, http.StatusCreated},
		{http.MethodPut, "/api/v1/dim-commodity/1", `{"commodity_id":1,"commodity_name":"Beras Premium"}`, http.StatusOK},
		{http.MethodPost, "/api/v1/dim-expense", `{"expense_id":1,"expense_name":"Listrik"}`, http.StatusCreated},
		{http.MethodPost, "/api/v1/dim-region", `{"region_id":1,"region_name":"DKI Jakarta"}`, http.StatusCreated},
		{http.MethodPost, "/api/v1/dim-demographic", `{"gender":"Male","education_id":1,"education_name":"S1","income_id":1,"income_name":"5-10jt"}`, http.StatusCreated},
		{http.MethodPost, "/api/v1/dim-respondent", `{"respondent_id":1,"respondent_name":"Budi","demographic_sk":1}`, http.StatusCreated},
		// Facts
		{http.MethodPost, "/api/v1/fact-commodity-prices", `{"date_key":20261201,"response_id":1,"commodity_sk":1,"respondent_sk":1,"region_sk":1,"price":15500.5,"response_count":1}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/fact-commodity-prices/1", "", http.StatusOK},
		{http.MethodPatch, "/api/v1/fact-commodity-prices/1", `{"date_key":20261201,"commodity_sk":1,"respondent_sk":1,"region_sk":1,"price":16000.25,"response_count":1}`, http.StatusOK},
		{http.MethodPost, "/api/v1/fact-expense-transactions", `{"date_key":20261201,"response_id":2,"expense_sk":1,"respondent_sk":1,"region_sk":1,"amount":350000.75,"response_count":1}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/fact-expense-transactions/2", "", http.StatusOK},
		// Cubes
		{http.MethodPost, "/api/v1/cube-commodity-prices", `{"month_date_key":20261201,"year_month":202612,"region_sk":1,"region_name":"DKI Jakarta","commodity_sk":1,"commodity_name":"Beras Premium","avg_price":16000.25,"min_price":15500.5,"max_price":16500,"response_total":2}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/cube-commodity-prices/202612", "", http.StatusOK},
		{http.MethodPost, "/api/v1/cube-expense-transactions", `{"month_date_key":20261201,"year_month":202612,"region_sk":1,"region_name":"DKI Jakarta","expense_sk":1,"expense_name":"Listrik","demographic_sk":1,"gender":"Male","education_name":"S1","income_name":"5-10jt","avg_amount":350000.75,"min_amount":300000,"max_amount":400000,"response_total":2}`, http.StatusCreated},
		{http.MethodGet, "/api/v1/cube-expense-transactions/202612", "", http.StatusOK},
		// Deletes (SCD2 expire + hard deletes)
		{http.MethodDelete, "/api/v1/cube-expense-transactions/202612", `{"region_sk":1,"expense_sk":1,"demographic_sk":1}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/cube-commodity-prices/202612", `{"region_sk":1,"commodity_sk":1}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/fact-expense-transactions/2", `{"expense_sk":1}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/fact-commodity-prices/1", `{"commodity_sk":1}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/dim-respondent/1", `{}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/dim-commodity/1", `{}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/dim-expense/1", `{}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/dim-region/1", `{}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/dim-demographic/1", "", http.StatusOK},
		{http.MethodDelete, "/api/v1/dim-date/20261201", "", http.StatusOK},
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
