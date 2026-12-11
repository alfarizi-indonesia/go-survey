/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for cube-expense-transactions OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch cube-expense-transactions hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { cubeExpenseTransactionsService } from '../api/cubeExpenseTransactions.service';

export const CUBE_EXPENSE_TRANSACTIONS_QUERY_KEY = ['cube-expense-transactions'] as const;
export const cubeExpenseTransactionsHooks = createReadOnlyHooks(CUBE_EXPENSE_TRANSACTIONS_QUERY_KEY, cubeExpenseTransactionsService);
