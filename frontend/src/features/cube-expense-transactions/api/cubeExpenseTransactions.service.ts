/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeExpenseTransactionsService API class extending BaseCrudService for /api/v1/cube-expense-transactions
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch CubeExpenseTransactionsService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { CubeExpenseTransaction } from '../types/cubeExpenseTransactions.types';

export class CubeExpenseTransactionsService extends BaseReadOnlyService<CubeExpenseTransaction> {
  constructor() {
    super('/api/v1/cube-expense-transactions');
  }
}

export const cubeExpenseTransactionsService = new CubeExpenseTransactionsService();
