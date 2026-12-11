/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for dim-date OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so dim-date OLAP feature is read-only
export interface DimDate {
  date_key: number;
  date_full: string;
  day: number;
  month: number;
  month_name: string;
  quarter: number;
  year: number;
}
