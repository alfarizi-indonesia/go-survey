/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for ref_educations (educations feature)
import type { AuditFields } from '@/types/audit';

export interface Education extends AuditFields {
  education_id: number;
  name: string;
  description: string;
}

export interface EducationPayload {
  name: string;
  description?: string;
  created_by?: string;
  updated_by?: string;
}
