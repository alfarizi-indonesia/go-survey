/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for dim-date OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch dim-date hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { dimDateService } from '../api/dimDate.service';

export const DIM_DATE_QUERY_KEY = ['dim-date'] as const;
export const dimDateHooks = createReadOnlyHooks(DIM_DATE_QUERY_KEY, dimDateService);
