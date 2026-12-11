package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactCommodityPrice model struct matching fact_commodity_prices table schema in survey-olap.db
type FactCommodityPrice struct {
	DateKey       int     `json:"date_key"`
	ResponseID    int     `json:"response_id"`
	CommoditySK   int     `json:"commodity_sk"`
	RespondentSK  int     `json:"respondent_sk"`
	RegionSK      int     `json:"region_sk"`
	Price         float64 `json:"price"`
	ResponseCount int     `json:"response_count"`
}
