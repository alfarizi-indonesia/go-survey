/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for dim-demographic OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch dim-demographic hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { dimDemographicService } from '../api/dimDemographic.service';

export const DIM_DEMOGRAPHIC_QUERY_KEY = ['dim-demographic'] as const;
export const dimDemographicHooks = createReadOnlyHooks(DIM_DEMOGRAPHIC_QUERY_KEY, dimDemographicService);
