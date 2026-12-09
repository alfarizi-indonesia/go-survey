/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define shared AuditFields and SoftDeletePayload TypeScript interfaces
export interface AuditFields {
  created_at: string;
  created_by: string;
  updated_at: string;
  updated_by: string;
  deleted_at: string;
  deleted_by: string;
  is_deleted: number;
}

export interface SoftDeletePayload {
  updated_by?: string;
  deleted_by?: string;
}
