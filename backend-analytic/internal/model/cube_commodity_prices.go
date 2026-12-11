package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeCommodityPrice model struct matching cube_commodity_prices table schema in survey-olap.db
type CubeCommodityPrice struct {
	MonthDateKey  int     `json:"month_date_key"`
	YearMonth     int     `json:"year_month"`
	RegionSK      int     `json:"region_sk"`
	RegionName    string  `json:"region_name"`
	CommoditySK   int     `json:"commodity_sk"`
	CommodityName string  `json:"commodity_name"`
	AvgPrice      float64 `json:"avg_price"`
	MinPrice      float64 `json:"min_price"`
	MaxPrice      float64 `json:"max_price"`
	ResponseTotal int     `json:"response_total"`
}
