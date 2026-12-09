/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create respondents API service class extending BaseCrudService
import { BaseCrudService } from '@/lib/baseCrudService';
import type { Respondent, RespondentPayload } from '../types/respondents.types';

export class RespondentsService extends BaseCrudService<
  Respondent,
  RespondentPayload,
  RespondentPayload,
  RespondentPayload
> {
  constructor() {
    super('/api/v1/respondents');
  }
}

export const respondentsService = new RespondentsService();
