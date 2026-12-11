/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimCommodityService API class extending BaseCrudService for /api/v1/dim-commodity
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch DimCommodityService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { DimCommodity } from '../types/dimCommodity.types';

export class DimCommodityService extends BaseReadOnlyService<DimCommodity> {
  constructor() {
    super('/api/v1/dim-commodity');
  }
}

export const dimCommodityService = new DimCommodityService();
