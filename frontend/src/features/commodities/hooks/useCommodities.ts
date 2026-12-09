/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for commodities feature
import { createCrudHooks } from '@/lib/createCrudHooks';
import { commoditiesService } from '../api/commodities.service';

export const COMMODITIES_QUERY_KEY = ['commodities'] as const;
export const commoditiesHooks = createCrudHooks(COMMODITIES_QUERY_KEY, commoditiesService);
