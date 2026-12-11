/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDateService API class extending BaseCrudService for /api/v1/dim-date
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch DimDateService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { DimDate } from '../types/dimDate.types';

export class DimDateService extends BaseReadOnlyService<DimDate> {
  constructor() {
    super('/api/v1/dim-date');
  }
}

export const dimDateService = new DimDateService();
