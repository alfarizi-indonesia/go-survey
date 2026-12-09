/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for responses feature
import type { AuditFields } from '@/types/audit';

export interface SurveyResponse extends AuditFields {
  respon_id: number;
  respondent_id: number;
  question_id: number;
  answer: string;
}

export interface SurveyResponsePayload {
  respondent_id: number;
  question_id: number;
  answer: string;
  created_by?: string;
  updated_by?: string;
}
