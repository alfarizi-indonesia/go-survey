/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks for auth feature
import { createCrudHooks } from '@/lib/createCrudHooks';
import { authService } from '../api/auth.service';

export const AUTH_QUERY_KEY = ['auth-users'] as const;
export const authHooks = createCrudHooks(AUTH_QUERY_KEY, authService);
