package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDate model struct matching dim_date table schema in survey-olap.db
type DimDate struct {
	DateKey   int    `json:"date_key"`
	DateFull  string `json:"date_full"`
	Day       int    `json:"day"`
	Month     int    `json:"month"`
	MonthName string `json:"month_name"`
	Quarter   int    `json:"quarter"`
	Year      int    `json:"year"`
}
