/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for dim-demographic OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so dim-demographic OLAP feature is read-only
export interface DimDemographic {
  demographic_sk: number;
  gender: string;
  education_id: number | null;
  education_name: string;
  income_id: number | null;
  income_name: string;
}
