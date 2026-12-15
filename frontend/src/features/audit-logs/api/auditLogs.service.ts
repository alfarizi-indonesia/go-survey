/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Create AuditLogsService extending BaseReadOnlyService for /api/v1/audit-logs (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { AuditLog } from '../types/auditLogs.types';

export class AuditLogsService extends BaseReadOnlyService<AuditLog> {
  constructor() {
    super('/api/v1/audit-logs');
  }
}

export const auditLogsService = new AuditLogsService();
