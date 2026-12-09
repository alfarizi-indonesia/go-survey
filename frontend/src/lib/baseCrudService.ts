/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create generic BaseCrudService class for standard View/Create/Update/Amend/Delete endpoints
import { httpClient, type HttpClient } from './httpClient';
import type { SoftDeletePayload } from '@/types/audit';

export class BaseCrudService<
  TModel,
  TCreate = Partial<TModel>,
  TUpdate = Partial<TModel>,
  TAmend = Partial<TModel>,
> {
  protected readonly endpoint: string;
  protected readonly client: HttpClient;

  constructor(endpoint: string, client: HttpClient = httpClient) {
    this.endpoint = endpoint;
    this.client = client;
  }

  viewAll(): Promise<TModel[]> {
    return this.client.get<TModel[]>(this.endpoint);
  }

  viewById(id: number | string): Promise<TModel> {
    return this.client.get<TModel>(`${this.endpoint}/${id}`);
  }

  create(payload: TCreate): Promise<TModel> {
    return this.client.post<TModel>(this.endpoint, payload);
  }

  updateById(id: number | string, payload: TUpdate): Promise<TModel> {
    return this.client.put<TModel>(`${this.endpoint}/${id}`, payload);
  }

  amendById(id: number | string, payload: TAmend): Promise<TModel> {
    return this.client.patch<TModel>(`${this.endpoint}/${id}`, payload);
  }

  deleteById(id: number | string, payload?: SoftDeletePayload): Promise<TModel> {
    return this.client.delete<TModel>(`${this.endpoint}/${id}`, payload);
  }
}
