/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for regions feature
import { createCrudHooks } from '@/lib/createCrudHooks';
import { regionsService } from '../api/regions.service';

export const REGIONS_QUERY_KEY = ['regions'] as const;
export const regionsHooks = createCrudHooks(REGIONS_QUERY_KEY, regionsService);
