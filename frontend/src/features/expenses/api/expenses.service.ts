/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create expenses API service class extending BaseCrudService
import { BaseCrudService } from '@/lib/baseCrudService';
import type { Expense, ExpensePayload } from '../types/expenses.types';

export class ExpensesService extends BaseCrudService<
  Expense,
  ExpensePayload,
  ExpensePayload,
  ExpensePayload
> {
  constructor() {
    super('/api/v1/expenses');
  }
}

export const expensesService = new ExpensesService();
