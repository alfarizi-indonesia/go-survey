/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create IncomesService API class extending BaseCrudService for ref_incomes
import { BaseCrudService } from '@/lib/baseCrudService';
import type { Income, IncomePayload } from '../types/incomes.types';

export class IncomesService extends BaseCrudService<
  Income,
  IncomePayload,
  IncomePayload,
  IncomePayload
> {
  constructor() {
    super('/api/v1/incomes');
  }
}

export const incomesService = new IncomesService();
