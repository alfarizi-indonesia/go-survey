/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for dim-region OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so dim-region OLAP feature is read-only
export interface DimRegion {
  region_sk: number;
  region_id: number;
  region_name: string;
  effective_from: string;
  effective_to: string;
  is_current: number;
}
