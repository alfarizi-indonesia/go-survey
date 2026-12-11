/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimExpenseService API class extending BaseCrudService for /api/v1/dim-expense
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch DimExpenseService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { DimExpense } from '../types/dimExpense.types';

export class DimExpenseService extends BaseReadOnlyService<DimExpense> {
  constructor() {
    super('/api/v1/dim-expense');
  }
}

export const dimExpenseService = new DimExpenseService();
