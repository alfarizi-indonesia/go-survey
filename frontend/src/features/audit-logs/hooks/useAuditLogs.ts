/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Create TanStack Query read-only hooks for audit-logs OLTP feature
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { auditLogsService } from '../api/auditLogs.service';

export const AUDIT_LOGS_QUERY_KEY = ['audit-logs'] as const;
export const auditLogsHooks = createReadOnlyHooks(AUDIT_LOGS_QUERY_KEY, auditLogsService);
