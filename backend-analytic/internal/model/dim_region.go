package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRegion model struct matching dim_region table schema in survey-olap.db
type DimRegion struct {
	RegionSK      int    `json:"region_sk"`
	RegionID      int    `json:"region_id"`
	RegionName    string `json:"region_name"`
	EffectiveFrom string `json:"effective_from"`
	EffectiveTo   string `json:"effective_to"`
	IsCurrent     int    `json:"is_current"`
}
