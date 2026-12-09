package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create Respondent model struct matching respondents table schema in survey-oltp.db
type Respondent struct {
	RespondentID int    `json:"respondent_id"`
	Name         string `json:"name"`
	DOB          string `json:"dob"`
	Address      string `json:"address"`
	Phone        string `json:"phone"`
	Email        string `json:"email"`
	Gender       string `json:"gender"`
	Education    string `json:"education"`
	Income       string `json:"income"`
	RegionID     *int   `json:"region_id"`
	CreatedAt    string `json:"created_at"`
	CreatedBy    string `json:"created_by"`
	UpdatedAt    string `json:"updated_at"`
	UpdatedBy    string `json:"updated_by"`
	DeletedAt    string `json:"deleted_at"`
	DeletedBy    string `json:"deleted_by"`
	IsDeleted    int    `json:"is_deleted"`
}
