package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimCommodity model struct matching dim_commodity table schema in survey-olap.db
type DimCommodity struct {
	CommoditySK   int    `json:"commodity_sk"`
	CommodityID   int    `json:"commodity_id"`
	CommodityName string `json:"commodity_name"`
	EffectiveFrom string `json:"effective_from"`
	EffectiveTo   string `json:"effective_to"`
	IsCurrent     int    `json:"is_current"`
}
