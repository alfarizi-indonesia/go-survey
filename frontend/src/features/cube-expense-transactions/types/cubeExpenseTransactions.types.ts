/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for cube-expense-transactions OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so cube-expense-transactions OLAP feature is read-only
export interface CubeExpenseTransaction {
  month_date_key: number;
  year_month: number;
  region_sk: number;
  region_name: string;
  expense_sk: number;
  expense_name: string;
  demographic_sk: number;
  gender: string;
  education_name: string;
  income_name: string;
  avg_amount: number;
  min_amount: number;
  max_amount: number;
  response_total: number;
}
