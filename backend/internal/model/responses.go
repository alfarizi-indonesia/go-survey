package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create Response model struct matching responses table schema in survey-oltp.db
type Response struct {
	ResponID     int    `json:"respon_id"`
	RespondentID int    `json:"respondent_id"`
	QuestionID   int    `json:"question_id"`
	Answer       string `json:"answer"`
	CreatedAt    string `json:"created_at"`
	CreatedBy    string `json:"created_by"`
	UpdatedAt    string `json:"updated_at"`
	UpdatedBy    string `json:"updated_by"`
	DeletedAt    string `json:"deleted_at"`
	DeletedBy    string `json:"deleted_by"`
	IsDeleted    int    `json:"is_deleted"`
}
