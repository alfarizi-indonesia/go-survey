/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create commodities API service class extending BaseCrudService
import { BaseCrudService } from '@/lib/baseCrudService';
import type { Commodity, CommodityPayload } from '../types/commodities.types';

export class CommoditiesService extends BaseCrudService<
  Commodity,
  CommodityPayload,
  CommodityPayload,
  CommodityPayload
> {
  constructor() {
    super('/api/v1/commodities');
  }
}

export const commoditiesService = new CommoditiesService();
