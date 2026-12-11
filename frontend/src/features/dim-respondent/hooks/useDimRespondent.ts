/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for dim-respondent OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch dim-respondent hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { dimRespondentService } from '../api/dimRespondent.service';

export const DIM_RESPONDENT_QUERY_KEY = ['dim-respondent'] as const;
export const dimRespondentHooks = createReadOnlyHooks(DIM_RESPONDENT_QUERY_KEY, dimRespondentService);
