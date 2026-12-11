/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimRespondentPage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make DimRespondentPage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { dimRespondentHooks } from '../hooks/useDimRespondent';
import type { DimRespondent } from '../types/dimRespondent.types';

export function DimRespondentPage() {
  return (
    <ResourceCrudPage<DimRespondent>
      title="Dim Respondent"
      description="View OLAP respondent dimension"
      endpointLabel="/api/v1/dim-respondent"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => row.respondent_sk}
      columns={[
        { key: 'respondent_sk', header: 'SK', render: (r) => r.respondent_sk },
        { key: 'respondent_id', header: 'Respondent ID', render: (r) => r.respondent_id },
        { key: 'respondent_name', header: 'Respondent Name', render: (r) => <strong>{r.respondent_name || '—'}</strong> },
        { key: 'demographic_sk', header: 'Demographic SK', render: (r) => r.demographic_sk ?? '—' },
        { key: 'effective_from', header: 'Effective From', render: (r) => r.effective_from || '—' },
        { key: 'is_current', header: 'Current', render: (r) => <span className={`badge ${r.is_current === 1 ? 'badge-green' : 'badge-gray'}`}>{r.is_current === 1 ? 'Active' : 'Expired'}</span> },
      ]}
      listQuery={dimRespondentHooks.useList()}
    />
  );
}
