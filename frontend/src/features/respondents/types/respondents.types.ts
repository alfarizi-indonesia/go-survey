/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for respondents feature
import type { AuditFields } from '@/types/audit';

export interface Respondent extends AuditFields {
  respondent_id: number;
  name: string;
  dob: string;
  address: string;
  phone: string;
  email: string;
  gender: string;
  education: string;
  income: string;
  region_id: number | null;
}

export interface RespondentPayload {
  name: string;
  dob?: string;
  address?: string;
  phone?: string;
  email?: string;
  gender?: string;
  education?: string;
  income?: string;
  region_id: number | null;
  created_by?: string;
  updated_by?: string;
}
