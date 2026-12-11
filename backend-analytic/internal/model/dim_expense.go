package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimExpense model struct matching dim_expense table schema in survey-olap.db
type DimExpense struct {
	ExpenseSK     int    `json:"expense_sk"`
	ExpenseID     int    `json:"expense_id"`
	ExpenseName   string `json:"expense_name"`
	EffectiveFrom string `json:"effective_from"`
	EffectiveTo   string `json:"effective_to"`
	IsCurrent     int    `json:"is_current"`
}
