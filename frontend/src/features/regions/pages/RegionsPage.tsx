/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create regions management page using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { regionsHooks } from '../hooks/useRegions';
import type { Region, RegionPayload } from '../types/regions.types';

export function RegionsPage() {
  return (
    <ResourceCrudPage<Region, RegionPayload>
      title="Regions"
      description="Manage master geographical regions"
      endpointLabel="/api/v1/regions"
      getId={(row) => row.region_id}
      columns={[
        { key: 'region_id', header: 'ID', render: (r) => r.region_id },
        { key: 'name', header: 'Region Name', render: (r) => <strong>{r.name}</strong> },
        { key: 'created_at', header: 'Created At', render: (r) => r.created_at || '—' },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[{ name: 'name', label: 'Region Name', type: 'text', required: true }]}
      toFormValues={(row) => ({ name: row?.name ?? '' })}
      fromFormValues={(values, mode) => ({
        name: String(values.name ?? ''),
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={regionsHooks.useList()}
      createMutation={regionsHooks.useCreate()}
      updateMutation={regionsHooks.useUpdate()}
      amendMutation={regionsHooks.useAmend()}
      deleteMutation={regionsHooks.useDelete()}
    />
  );
}
