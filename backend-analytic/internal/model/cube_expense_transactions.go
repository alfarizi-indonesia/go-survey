package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeExpenseTransaction model struct matching cube_expense_transactions table schema in survey-olap.db
type CubeExpenseTransaction struct {
	MonthDateKey  int     `json:"month_date_key"`
	YearMonth     int     `json:"year_month"`
	RegionSK      int     `json:"region_sk"`
	RegionName    string  `json:"region_name"`
	ExpenseSK     int     `json:"expense_sk"`
	ExpenseName   string  `json:"expense_name"`
	DemographicSK int     `json:"demographic_sk"`
	Gender        string  `json:"gender"`
	EducationName string  `json:"education_name"`
	IncomeName    string  `json:"income_name"`
	AvgAmount     float64 `json:"avg_amount"`
	MinAmount     float64 `json:"min_amount"`
	MaxAmount     float64 `json:"max_amount"`
	ResponseTotal int     `json:"response_total"`
}
