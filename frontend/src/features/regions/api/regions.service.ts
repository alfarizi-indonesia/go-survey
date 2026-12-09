/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create regions API service class extending BaseCrudService
import { BaseCrudService } from '@/lib/baseCrudService';
import type { Region, RegionPayload } from '../types/regions.types';

export class RegionsService extends BaseCrudService<
  Region,
  RegionPayload,
  RegionPayload,
  RegionPayload
> {
  constructor() {
    super('/api/v1/regions');
  }
}

export const regionsService = new RegionsService();
