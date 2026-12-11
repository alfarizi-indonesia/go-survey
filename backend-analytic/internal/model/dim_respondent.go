package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRespondent model struct matching dim_respondent table schema in survey-olap.db
type DimRespondent struct {
	RespondentSK   int    `json:"respondent_sk"`
	RespondentID   int    `json:"respondent_id"`
	RespondentName string `json:"respondent_name"`
	DemographicSK  *int   `json:"demographic_sk"`
	EffectiveFrom  string `json:"effective_from"`
	EffectiveTo    string `json:"effective_to"`
	IsCurrent      int    `json:"is_current"`
}
