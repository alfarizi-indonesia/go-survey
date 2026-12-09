/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create TanStack Query CRUD hooks factory wrapping BaseCrudService
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { BaseCrudService } from './baseCrudService';
import type { SoftDeletePayload } from '@/types/audit';

export function createCrudHooks<
  TModel,
  TCreate = Partial<TModel>,
  TUpdate = Partial<TModel>,
  TAmend = Partial<TModel>,
>(queryKey: readonly string[], service: BaseCrudService<TModel, TCreate, TUpdate, TAmend>) {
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

    useCreate() {
      const qc = useQueryClient();
      return useMutation({
        mutationFn: (payload: TCreate) => service.create(payload),
        onSuccess: () => qc.invalidateQueries({ queryKey }),
      });
    },

    useUpdate() {
      const qc = useQueryClient();
      return useMutation({
        mutationFn: ({ id, payload }: { id: number | string; payload: TUpdate }) =>
          service.updateById(id, payload),
        onSuccess: () => qc.invalidateQueries({ queryKey }),
      });
    },

    useAmend() {
      const qc = useQueryClient();
      return useMutation({
        mutationFn: ({ id, payload }: { id: number | string; payload: TAmend }) =>
          service.amendById(id, payload),
        onSuccess: () => qc.invalidateQueries({ queryKey }),
      });
    },

    useDelete() {
      const qc = useQueryClient();
      return useMutation({
        mutationFn: ({ id, payload }: { id: number | string; payload?: SoftDeletePayload }) =>
          service.deleteById(id, payload),
        onSuccess: () => qc.invalidateQueries({ queryKey }),
      });
    },
  };
}
