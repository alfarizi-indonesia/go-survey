/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactExpenseTransactionsService API class extending BaseCrudService for /api/v1/fact-expense-transactions
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch FactExpenseTransactionsService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { FactExpenseTransaction } from '../types/factExpenseTransactions.types';

export class FactExpenseTransactionsService extends BaseReadOnlyService<FactExpenseTransaction> {
  constructor() {
    super('/api/v1/fact-expense-transactions');
  }
}

export const factExpenseTransactionsService = new FactExpenseTransactionsService();
