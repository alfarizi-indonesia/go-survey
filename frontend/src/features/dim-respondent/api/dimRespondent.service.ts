/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRespondentService API class extending BaseCrudService for /api/v1/dim-respondent
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Switch DimRespondentService to BaseReadOnlyService (view-only)
import { BaseReadOnlyService } from '@/lib/baseReadOnlyService';
import type { DimRespondent } from '../types/dimRespondent.types';

export class DimRespondentService extends BaseReadOnlyService<DimRespondent> {
  constructor() {
    super('/api/v1/dim-respondent');
  }
}

export const dimRespondentService = new DimRespondentService();
