/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for questionnaires feature
import type { AuditFields } from '@/types/audit';

export interface Questionnaire extends AuditFields {
  questionnaire_id: number;
  subject: string;
  description: string;
  is_commodity: number;
  is_expense: number;
}

export interface QuestionnairePayload {
  subject: string;
  description?: string;
  is_commodity: number;
  is_expense: number;
  created_by?: string;
  updated_by?: string;
}
