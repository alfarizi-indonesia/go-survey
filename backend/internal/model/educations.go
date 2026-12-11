package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create Education model struct matching ref_educations table schema in survey-oltp.db
type Education struct {
	EducationID int    `json:"education_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	CreatedBy   string `json:"created_by"`
	UpdatedAt   string `json:"updated_at"`
	UpdatedBy   string `json:"updated_by"`
	DeletedAt   string `json:"deleted_at"`
	DeletedBy   string `json:"deleted_by"`
	IsDeleted   int    `json:"is_deleted"`
}
