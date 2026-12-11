package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create Respondent model struct matching respondents table schema in survey-oltp.db
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Replace Education and Income string fields with nullable EducationID and IncomeID integer fields
type Respondent struct {
	RespondentID int    `json:"respondent_id"`
	Name         string `json:"name"`
	DOB          string `json:"dob"`
	Address      string `json:"address"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	Gender       string `json:"gender"`
	EducationID  *int   `json:"education_id"`
	IncomeID     *int   `json:"income_id"`
	RegionID     *int   `json:"region_id"`
	CreatedAt    string `json:"created_at"`
	CreatedBy    string `json:"created_by"`
	UpdatedAt    string `json:"updated_at"`
	UpdatedBy    string `json:"updated_by"`
	DeletedAt    string `json:"deleted_at"`
	DeletedBy    string `json:"deleted_by"`
	IsDeleted    int    `json:"is_deleted"`
}
