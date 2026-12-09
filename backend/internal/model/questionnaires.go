package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create Questionnaire model struct matching questionnaires table schema in survey-oltp.db
type Questionnaire struct {
	QuestionnaireID int    `json:"questionnaire_id"`
	Subject         string `json:"subject"`
	Description     string `json:"description"`
	IsCommodity     int    `json:"is_commodity"`
	IsExpense       int    `json:"is_expense"`
	CreatedAt       string `json:"created_at"`
	CreatedBy       string `json:"created_by"`
	UpdatedAt       string `json:"updated_at"`
	UpdatedBy       string `json:"updated_by"`
	DeletedAt       string `json:"deleted_at"`
	DeletedBy       string `json:"deleted_by"`
	IsDeleted       int    `json:"is_deleted"`
}
