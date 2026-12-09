/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for questions feature
import { createCrudHooks } from '@/lib/createCrudHooks';
import { questionsService } from '../api/questions.service';

export const QUESTIONS_QUERY_KEY = ['questions'] as const;
export const questionsHooks = createCrudHooks(QUESTIONS_QUERY_KEY, questionsService);
