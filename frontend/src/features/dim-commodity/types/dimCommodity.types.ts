/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for dim-commodity OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so dim-commodity OLAP feature is read-only
export interface DimCommodity {
  commodity_sk: number;
  commodity_id: number;
  commodity_name: string;
  effective_from: string;
  effective_to: string;
  is_current: number;
}
