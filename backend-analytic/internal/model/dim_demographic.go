package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDemographic model struct matching dim_demographic table schema in survey-olap.db
type DimDemographic struct {
	DemographicSK int    `json:"demographic_sk"`
	Gender        string `json:"gender"`
	EducationID   *int   `json:"education_id"`
	EducationName string `json:"education_name"`
	IncomeID      *int   `json:"income_id"`
	IncomeName    string `json:"income_name"`
}
