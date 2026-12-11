/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDemographicService API class extending BaseCrudService for /api/v1/dim-demographic
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch DimDemographicService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { DimDemographic } from '../types/dimDemographic.types';

export class DimDemographicService extends BaseReadOnlyService<DimDemographic> {
  constructor() {
    super('/api/v1/dim-demographic');
  }
}

export const dimDemographicService = new DimDemographicService();
