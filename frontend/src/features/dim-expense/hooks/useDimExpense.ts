/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for dim-expense OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch dim-expense hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { dimExpenseService } from '../api/dimExpense.service';

export const DIM_EXPENSE_QUERY_KEY = ['dim-expense'] as const;
export const dimExpenseHooks = createReadOnlyHooks(DIM_EXPENSE_QUERY_KEY, dimExpenseService);
