/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for dim-commodity OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch dim-commodity hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { dimCommodityService } from '../api/dimCommodity.service';

export const DIM_COMMODITY_QUERY_KEY = ['dim-commodity'] as const;
export const dimCommodityHooks = createReadOnlyHooks(DIM_COMMODITY_QUERY_KEY, dimCommodityService);
