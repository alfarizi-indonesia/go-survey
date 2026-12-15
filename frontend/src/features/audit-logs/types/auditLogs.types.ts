/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Define TypeScript model interface for read-only audit-logs OLTP feature
export interface AuditLog {
  audit_id: number;
  table_name: string;
  record_id: number;
  action_id: number;
  action_reason: string | null;
  old_values: string | null;
  new_values: string | null;
  changed_columns: string | null;
  updated_at: string;
  updated_by: string;
  olap_synced: number;
}
