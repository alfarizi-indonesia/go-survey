/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for educations feature (ref_educations)
import { createCrudHooks } from '@/lib/createCrudHooks';
import { educationsService } from '../api/educations.service';

export const EDUCATIONS_QUERY_KEY = ['educations'] as const;
export const educationsHooks = createCrudHooks(EDUCATIONS_QUERY_KEY, educationsService);
