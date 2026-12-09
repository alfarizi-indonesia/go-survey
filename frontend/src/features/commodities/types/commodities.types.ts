/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Define TypeScript model and payload interfaces for commodities feature
import type { AuditFields } from '@/types/audit';

export interface Commodity extends AuditFields {
  commodity_id: number;
  name: string;
}

export interface CommodityPayload {
  name: string;
  created_by?: string;
  updated_by?: string;
}
