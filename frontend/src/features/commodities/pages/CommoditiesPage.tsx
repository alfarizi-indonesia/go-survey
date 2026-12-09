/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create commodities management page using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { commoditiesHooks } from '../hooks/useCommodities';
import type { Commodity, CommodityPayload } from '../types/commodities.types';

export function CommoditiesPage() {
  return (
    <ResourceCrudPage<Commodity, CommodityPayload>
      title="Commodities"
      description="Manage master commodity reference items"
      endpointLabel="/api/v1/commodities"
      getId={(row) => row.commodity_id}
      columns={[
        { key: 'commodity_id', header: 'ID', render: (r) => r.commodity_id },
        { key: 'name', header: 'Name', render: (r) => <strong>{r.name}</strong> },
        { key: 'created_at', header: 'Created At', render: (r) => r.created_at || '—' },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[{ name: 'name', label: 'Commodity Name', type: 'text', required: true }]}
      toFormValues={(row) => ({ name: row?.name ?? '' })}
      fromFormValues={(values, mode) => ({
        name: String(values.name ?? ''),
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={commoditiesHooks.useList()}
      createMutation={commoditiesHooks.useCreate()}
      updateMutation={commoditiesHooks.useUpdate()}
      amendMutation={commoditiesHooks.useAmend()}
      deleteMutation={commoditiesHooks.useDelete()}
    />
  );
}
