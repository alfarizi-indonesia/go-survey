/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeCommodityPricesService API class extending BaseCrudService for /api/v1/cube-commodity-prices
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch CubeCommodityPricesService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { CubeCommodityPrice } from '../types/cubeCommodityPrices.types';

export class CubeCommodityPricesService extends BaseReadOnlyService<CubeCommodityPrice> {
  constructor() {
    super('/api/v1/cube-commodity-prices');
  }
}

export const cubeCommodityPricesService = new CubeCommodityPricesService();
