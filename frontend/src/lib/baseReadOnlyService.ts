/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create generic BaseReadOnlyService class exposing only viewAll and viewById for read-only OLAP endpoints
import { httpClient, type HttpClient } from './httpClient';

export class BaseReadOnlyService<TModel> {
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
}
