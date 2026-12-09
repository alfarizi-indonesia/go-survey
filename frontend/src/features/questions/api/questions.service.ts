/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create questions API service class extending BaseCrudService
import { BaseCrudService } from '@/lib/baseCrudService';
import type { Question, QuestionPayload } from '../types/questions.types';

export class QuestionsService extends BaseCrudService<
  Question,
  QuestionPayload,
  QuestionPayload,
  QuestionPayload
> {
  constructor() {
    super('/api/v1/questions');
  }
}

export const questionsService = new QuestionsService();
