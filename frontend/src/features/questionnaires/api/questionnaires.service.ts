/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create questionnaires API service class extending BaseCrudService
import { BaseCrudService } from '@/lib/baseCrudService';
import type { Questionnaire, QuestionnairePayload } from '../types/questionnaires.types';

export class QuestionnairesService extends BaseCrudService<
  Questionnaire,
  QuestionnairePayload,
  QuestionnairePayload,
  QuestionnairePayload
> {
  constructor() {
    super('/api/v1/questionnaires');
  }
}

export const questionnairesService = new QuestionnairesService();
