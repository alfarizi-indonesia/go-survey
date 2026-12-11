/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for ref_incomes (incomes feature)
import type { AuditFields } from '@/types/audit';

export interface Income extends AuditFields {
  income_id: number;
  name: string;
  description: string;
}

export interface IncomePayload {
  name: string;
  description?: string;
  created_by?: string;
  updated_by?: string;
}
