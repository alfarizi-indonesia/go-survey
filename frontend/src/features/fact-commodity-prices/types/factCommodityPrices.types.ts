/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for fact-commodity-prices OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so fact-commodity-prices OLAP feature is read-only
export interface FactCommodityPrice {
  date_key: number;
  response_id: number;
  commodity_sk: number;
  respondent_sk: number;
  region_sk: number;
  price: number;
  response_count: number;
}
