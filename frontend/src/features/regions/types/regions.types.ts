/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for regions feature
import type { AuditFields } from '@/types/audit';

export interface Region extends AuditFields {
  region_id: number;
  name: string;
}

export interface RegionPayload {
  name: string;
  created_by?: string;
  updated_by?: string;
}
