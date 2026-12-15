/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Create read-only AuditLogsPage displaying OLTP audit_logs records (view-only)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { auditLogsHooks } from '../hooks/useAuditLogs';
import type { AuditLog } from '../types/auditLogs.types';

const ACTION_LABELS: Record<number, { label: string; className: string }> = {
  2: { label: '2 - Create', className: 'badge badge-green' },
  3: { label: '3 - Update', className: 'badge badge-blue' },
  4: { label: '4 - Delete', className: 'badge badge-gray' },
  5: { label: '5 - Amend', className: 'badge badge-blue' },
};

function renderJsonPreview(value: string | null) {
  if (!value) return '—';
  const preview = value.length > 72 ? `${value.slice(0, 72)}…` : value;
  return (
    <code title={value} style={{ fontSize: '0.78rem', wordBreak: 'break-all' }}>
      {preview}
    </code>
  );
}

export function AuditLogsPage() {
  return (
    <ResourceCrudPage<AuditLog>
      title="Audit Logs"
      description="View OLTP audit_logs trailing records for Create, Update, Delete, and Amend operations"
      endpointLabel="/api/v1/audit-logs"
      backendHostLabel="localhost:8080"
      readOnly
      getId={(row) => row.audit_id}
      columns={[
        { key: 'audit_id', header: 'Audit ID', render: (r) => <strong>{r.audit_id}</strong> },
        { key: 'table_name', header: 'Table', render: (r) => <code>{r.table_name}</code> },
        { key: 'record_id', header: 'Record ID', render: (r) => r.record_id },
        {
          key: 'action_id',
          header: 'Action',
          render: (r) => {
            const meta = ACTION_LABELS[r.action_id] ?? {
              label: String(r.action_id),
              className: 'badge badge-gray',
            };
            return <span className={meta.className}>{meta.label}</span>;
          },
        },
        { key: 'action_reason', header: 'Reason', render: (r) => r.action_reason || '—' },
        { key: 'changed_columns', header: 'Changed Columns', render: (r) => renderJsonPreview(r.changed_columns) },
        { key: 'old_values', header: 'Old Values', render: (r) => renderJsonPreview(r.old_values) },
        { key: 'new_values', header: 'New Values', render: (r) => renderJsonPreview(r.new_values) },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
        { key: 'updated_by', header: 'Updated By', render: (r) => r.updated_by || '—' },
        {
          key: 'olap_synced',
          header: 'OLAP Synced',
          render: (r) => (
            <span className={r.olap_synced === 1 ? 'badge badge-green' : 'badge badge-gray'}>
              {r.olap_synced === 1 ? 'Synced (1)' : 'Pending (0)'}
            </span>
          ),
        },
      ]}
      listQuery={auditLogsHooks.useList()}
    />
  );
}
