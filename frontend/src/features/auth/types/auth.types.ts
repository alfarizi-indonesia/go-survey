/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for auth feature
import type { AuditFields } from '@/types/audit';

export interface AuthUser extends AuditFields {
  user_id: number;
  user_name: string;
  full_name: string;
  email: string;
}

export interface AuthUserPayload {
  user_name: string;
  full_name: string;
  email?: string;
  created_by?: string;
  updated_by?: string;
}
