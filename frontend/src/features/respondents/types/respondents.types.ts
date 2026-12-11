/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for respondents feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Replace education and income string fields with education_id and income_id nullable integer references
import type { AuditFields } from '@/types/audit';

export interface Respondent extends AuditFields {
  respondent_id: number;
  name: string;
  dob: string;
  address: string;
  phone: string;
  email: string;
  gender: string;
  education_id: number | null;
  income_id: number | null;
  region_id: number | null;
}

export interface RespondentPayload {
  name: string;
  dob?: string;
  address?: string;
  phone?: string;
  email?: string;
  gender?: string;
  education_id: number | null;
  income_id: number | null;
  region_id: number | null;
  created_by?: string;
  updated_by?: string;
}
