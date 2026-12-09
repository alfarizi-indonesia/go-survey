package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create Question model struct matching questions table schema in survey-oltp.db
type Question struct {
	QuestionID      int    `json:"question_id"`
	QuestionnaireID int    `json:"questionnaire_id"`
	Question        string `json:"question"`
	CommodityID     *int   `json:"commodity_id"`
	ExpenseID       *int   `json:"expense_id"`
	CreatedAt       string `json:"created_at"`
	CreatedBy       string `json:"created_by"`
	UpdatedAt       string `json:"updated_at"`
	UpdatedBy       string `json:"updated_by"`
	DeletedAt       string `json:"deleted_at"`
	DeletedBy       string `json:"deleted_by"`
	IsDeleted       int    `json:"is_deleted"`
}
