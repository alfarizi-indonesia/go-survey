/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create TanStack Query read-only hooks factory exposing only useList and useDetail
import { useQuery } from '@tanstack/react-query';
import type { BaseReadOnlyService } from './baseReadOnlyService';

export function createReadOnlyHooks<TModel>(
  queryKey: readonly string[],
  service: BaseReadOnlyService<TModel>,
) {
  return {
    useList() {
      return useQuery({
        queryKey,
        queryFn: () => service.viewAll(),
      });
    },

    useDetail(id: number | string | undefined) {
      return useQuery({
        queryKey: [...queryKey, id],
        queryFn: () => service.viewById(id!),
        enabled: id !== undefined && id !== '',
      });
    },
  };
}
