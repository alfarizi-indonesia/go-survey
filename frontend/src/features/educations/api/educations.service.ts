/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create EducationsService API class extending BaseCrudService for ref_educations
import { BaseCrudService } from '@/lib/baseCrudService';
import type { Education, EducationPayload } from '../types/educations.types';

export class EducationsService extends BaseCrudService<
  Education,
  EducationPayload,
  EducationPayload,
  EducationPayload
> {
  constructor() {
    super('/api/v1/educations');
  }
}

export const educationsService = new EducationsService();
