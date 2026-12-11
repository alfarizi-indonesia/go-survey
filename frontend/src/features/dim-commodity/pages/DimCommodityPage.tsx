/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimCommodityPage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make DimCommodityPage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { dimCommodityHooks } from '../hooks/useDimCommodity';
import type { DimCommodity } from '../types/dimCommodity.types';

export function DimCommodityPage() {
  return (
    <ResourceCrudPage<DimCommodity>
      title="Dim Commodity"
      description="View OLAP commodity dimension"
      endpointLabel="/api/v1/dim-commodity"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => row.commodity_sk}
      columns={[
        { key: 'commodity_sk', header: 'SK', render: (r) => r.commodity_sk },
        { key: 'commodity_id', header: 'Commodity ID', render: (r) => r.commodity_id },
        { key: 'commodity_name', header: 'Commodity Name', render: (r) => <strong>{r.commodity_name || '—'}</strong> },
        { key: 'effective_from', header: 'Effective From', render: (r) => r.effective_from || '—' },
        { key: 'effective_to', header: 'Effective To', render: (r) => r.effective_to || '—' },
        { key: 'is_current', header: 'Current', render: (r) => <span className={`badge ${r.is_current === 1 ? 'badge-green' : 'badge-gray'}`}>{r.is_current === 1 ? 'Active' : 'Expired'}</span> },
      ]}
      listQuery={dimCommodityHooks.useList()}
    />
  );
}
