package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create Expense model struct matching expenses table schema in survey-oltp.db
type Expense struct {
	ExpenseID int    `json:"expense_id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	CreatedBy string `json:"created_by"`
	UpdatedAt string `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`
	DeletedAt string `json:"deleted_at"`
	DeletedBy string `json:"deleted_by"`
	IsDeleted int    `json:"is_deleted"`
}
