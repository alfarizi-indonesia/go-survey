/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for cube-commodity-prices OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch cube-commodity-prices hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { cubeCommodityPricesService } from '../api/cubeCommodityPrices.service';

export const CUBE_COMMODITY_PRICES_QUERY_KEY = ['cube-commodity-prices'] as const;
export const cubeCommodityPricesHooks = createReadOnlyHooks(CUBE_COMMODITY_PRICES_QUERY_KEY, cubeCommodityPricesService);
