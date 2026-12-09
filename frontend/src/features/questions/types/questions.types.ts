/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for questions feature
import type { AuditFields } from '@/types/audit';

export interface Question extends AuditFields {
  question_id: number;
  questionnaire_id: number;
  question: string;
  commodity_id: number | null;
  expense_id: number | null;
}

export interface QuestionPayload {
  questionnaire_id: number;
  question: string;
  commodity_id: number | null;
  expense_id: number | null;
  created_by?: string;
  updated_by?: string;
}
