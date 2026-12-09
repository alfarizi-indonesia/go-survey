/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for respondents feature
import { createCrudHooks } from '@/lib/createCrudHooks';
import { respondentsService } from '../api/respondents.service';

export const RESPONDENTS_QUERY_KEY = ['respondents'] as const;
export const respondentsHooks = createCrudHooks(RESPONDENTS_QUERY_KEY, respondentsService);
