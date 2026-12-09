/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for responses feature
import { createCrudHooks } from '@/lib/createCrudHooks';
import { responsesService } from '../api/responses.service';

export const RESPONSES_QUERY_KEY = ['responses'] as const;
export const responsesHooks = createCrudHooks(RESPONSES_QUERY_KEY, responsesService);
