/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for incomes feature (ref_incomes)
import { createCrudHooks } from '@/lib/createCrudHooks';
import { incomesService } from '../api/incomes.service';

export const INCOMES_QUERY_KEY = ['incomes'] as const;
export const incomesHooks = createCrudHooks(INCOMES_QUERY_KEY, incomesService);
