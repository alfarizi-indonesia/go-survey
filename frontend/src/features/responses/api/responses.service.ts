/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create responses API service class extending BaseCrudService
import { BaseCrudService } from '@/lib/baseCrudService';
import type { SurveyResponse, SurveyResponsePayload } from '../types/responses.types';

export class ResponsesService extends BaseCrudService<
  SurveyResponse,
  SurveyResponsePayload,
  SurveyResponsePayload,
  SurveyResponsePayload
> {
  constructor() {
    super('/api/v1/responses');
  }
}

export const responsesService = new ResponsesService();
