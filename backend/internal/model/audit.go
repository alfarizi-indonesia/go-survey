package model

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Create AuditLog model struct matching audit_logs table schema in survey-oltp.db
type AuditLog struct {
	AuditID        int     `json:"audit_id"`
	TableName      string  `json:"table_name"`
	RecordID       int     `json:"record_id"`
	ActionID       int     `json:"action_id"`
	ActionReason   *string `json:"action_reason"`
	OldValues      *string `json:"old_values"`
	NewValues      *string `json:"new_values"`
	ChangedColumns *string `json:"changed_columns"`
	UpdatedAt      string  `json:"updated_at"`
	UpdatedBy      string  `json:"updated_by"`
	OlapSynced     int     `json:"olap_synced"`
}
