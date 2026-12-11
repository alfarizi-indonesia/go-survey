/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for dim-region OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch dim-region hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { dimRegionService } from '../api/dimRegion.service';

export const DIM_REGION_QUERY_KEY = ['dim-region'] as const;
export const dimRegionHooks = createReadOnlyHooks(DIM_REGION_QUERY_KEY, dimRegionService);
