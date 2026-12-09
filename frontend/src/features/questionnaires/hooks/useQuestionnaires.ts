/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for questionnaires feature
import { createCrudHooks } from '@/lib/createCrudHooks';
import { questionnairesService } from '../api/questionnaires.service';

export const QUESTIONNAIRES_QUERY_KEY = ['questionnaires'] as const;
export const questionnairesHooks = createCrudHooks(QUESTIONNAIRES_QUERY_KEY, questionnairesService);
