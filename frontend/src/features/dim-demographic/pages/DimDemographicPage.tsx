/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDemographicPage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make DimDemographicPage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { dimDemographicHooks } from '../hooks/useDimDemographic';
import type { DimDemographic } from '../types/dimDemographic.types';

export function DimDemographicPage() {
  return (
    <ResourceCrudPage<DimDemographic>
      title="Dim Demographic"
      description="View OLAP demographic dimension"
      endpointLabel="/api/v1/dim-demographic"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => row.demographic_sk}
      columns={[
        { key: 'demographic_sk', header: 'SK', render: (r) => r.demographic_sk },
        { key: 'gender', header: 'Gender', render: (r) => <strong>{r.gender || '—'}</strong> },
        { key: 'education_id', header: 'Education ID', render: (r) => r.education_id ?? '—' },
        { key: 'education_name', header: 'Education Name', render: (r) => r.education_name || '—' },
        { key: 'income_id', header: 'Income ID', render: (r) => r.income_id ?? '—' },
        { key: 'income_name', header: 'Income Name', render: (r) => r.income_name || '—' },
      ]}
      listQuery={dimDemographicHooks.useList()}
    />
  );
}
