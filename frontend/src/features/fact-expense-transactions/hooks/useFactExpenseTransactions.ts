/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for fact-expense-transactions OLAP feature
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch fact-expense-transactions hooks to createReadOnlyHooks (view-only)
import { createReadOnlyHooks } from '@/lib/createReadOnlyHooks';
import { factExpenseTransactionsService } from '../api/factExpenseTransactions.service';

export const FACT_EXPENSE_TRANSACTIONS_QUERY_KEY = ['fact-expense-transactions'] as const;
export const factExpenseTransactionsHooks = createReadOnlyHooks(FACT_EXPENSE_TRANSACTIONS_QUERY_KEY, factExpenseTransactionsService);
