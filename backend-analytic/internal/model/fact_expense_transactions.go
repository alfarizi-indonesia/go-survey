package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactExpenseTransaction model struct matching fact_expense_transactions table schema in survey-olap.db
type FactExpenseTransaction struct {
	DateKey       int     `json:"date_key"`
	ResponseID    int     `json:"response_id"`
	ExpenseSK     int     `json:"expense_sk"`
	RespondentSK  int     `json:"respondent_sk"`
	RegionSK      int     `json:"region_sk"`
	Amount        float64 `json:"amount"`
	ResponseCount int     `json:"response_count"`
}
