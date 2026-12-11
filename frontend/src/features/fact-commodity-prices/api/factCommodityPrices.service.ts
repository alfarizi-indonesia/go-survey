/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactCommodityPricesService API class extending BaseCrudService for /api/v1/fact-commodity-prices
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch FactCommodityPricesService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { FactCommodityPrice } from '../types/factCommodityPrices.types';

export class FactCommodityPricesService extends BaseReadOnlyService<FactCommodityPrice> {
  constructor() {
    super('/api/v1/fact-commodity-prices');
  }
}

export const factCommodityPricesService = new FactCommodityPricesService();
