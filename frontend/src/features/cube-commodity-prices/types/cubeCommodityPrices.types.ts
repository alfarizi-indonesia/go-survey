/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for cube-commodity-prices OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so cube-commodity-prices OLAP feature is read-only
export interface CubeCommodityPrice {
  month_date_key: number;
  year_month: number;
  region_sk: number;
  region_name: string;
  commodity_sk: number;
  commodity_name: string;
  avg_price: number;
  min_price: number;
  max_price: number;
  response_total: number;
}
