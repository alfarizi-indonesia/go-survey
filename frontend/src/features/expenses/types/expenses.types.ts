/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for expenses feature
import type { AuditFields } from '@/types/audit';

export interface Expense extends AuditFields {
  expense_id: number;
  name: string;
}

export interface ExpensePayload {
  name: string;
  created_by?: string;
  updated_by?: string;
}
