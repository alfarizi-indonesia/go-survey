/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for dim-respondent OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so dim-respondent OLAP feature is read-only
export interface DimRespondent {
  respondent_sk: number;
  respondent_id: number;
  respondent_name: string;
  demographic_sk: number | null;
  effective_from: string;
  effective_to: string;
  is_current: number;
}
