/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRegionPage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make DimRegionPage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { dimRegionHooks } from '../hooks/useDimRegion';
import type { DimRegion } from '../types/dimRegion.types';

export function DimRegionPage() {
  return (
    <ResourceCrudPage<DimRegion>
      title="Dim Region"
      description="View OLAP region dimension"
      endpointLabel="/api/v1/dim-region"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => row.region_sk}
      columns={[
        { key: 'region_sk', header: 'SK', render: (r) => r.region_sk },
        { key: 'region_id', header: 'Region ID', render: (r) => r.region_id },
        { key: 'region_name', header: 'Region Name', render: (r) => <strong>{r.region_name || '—'}</strong> },
        { key: 'effective_from', header: 'Effective From', render: (r) => r.effective_from || '—' },
        { key: 'effective_to', header: 'Effective To', render: (r) => r.effective_to || '—' },
        { key: 'is_current', header: 'Current', render: (r) => <span className={`badge ${r.is_current === 1 ? 'badge-green' : 'badge-gray'}`}>{r.is_current === 1 ? 'Active' : 'Expired'}</span> },
      ]}
      listQuery={dimRegionHooks.useList()}
    />
  );
}
