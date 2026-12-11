/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for fact-expense-transactions OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Remove write payload interface so fact-expense-transactions OLAP feature is read-only
export interface FactExpenseTransaction {
  date_key: number;
  response_id: number;
  expense_sk: number;
  respondent_sk: number;
  region_sk: number;
  amount: number;
  response_count: number;
}
