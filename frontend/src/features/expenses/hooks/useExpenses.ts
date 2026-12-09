/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for expenses feature
import { createCrudHooks } from '@/lib/createCrudHooks';
import { expensesService } from '../api/expenses.service';

export const EXPENSES_QUERY_KEY = ['expenses'] as const;
export const expensesHooks = createCrudHooks(EXPENSES_QUERY_KEY, expensesService);
