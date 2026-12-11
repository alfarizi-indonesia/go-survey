/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for fact-commodity-prices OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch fact-commodity-prices hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { factCommodityPricesService } from '../api/factCommodityPrices.service';

export const FACT_COMMODITY_PRICES_QUERY_KEY = ['fact-commodity-prices'] as const;
export const factCommodityPricesHooks = createReadOnlyHooks(FACT_COMMODITY_PRICES_QUERY_KEY, factCommodityPricesService);
