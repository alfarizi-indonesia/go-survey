/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRegionService API class extending BaseCrudService for /api/v1/dim-region
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch DimRegionService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { DimRegion } from '../types/dimRegion.types';

export class DimRegionService extends BaseReadOnlyService<DimRegion> {
  constructor() {
    super('/api/v1/dim-region');
  }
}

export const dimRegionService = new DimRegionService();
