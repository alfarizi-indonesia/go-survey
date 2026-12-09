/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create auth API service class extending BaseCrudService
import { BaseCrudService } from '@/lib/baseCrudService';
import type { AuthUser, AuthUserPayload } from '../types/auth.types';

export class AuthService extends BaseCrudService<AuthUser, AuthUserPayload, AuthUserPayload, AuthUserPayload> {
  constructor() {
    super('/api/v1/auth');
  }
}

export const authService = new AuthService();
