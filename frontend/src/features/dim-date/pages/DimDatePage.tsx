/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimDatePage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make DimDatePage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { dimDateHooks } from '../hooks/useDimDate';
import type { DimDate } from '../types/dimDate.types';

export function DimDatePage() {
  return (
    <ResourceCrudPage<DimDate>
      title="Dim Date"
      description="View OLAP calendar date dimension"
      endpointLabel="/api/v1/dim-date"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => row.date_key}
      columns={[
        { key: 'date_key', header: 'Date Key', render: (r) => <strong>{r.date_key}</strong> },
        { key: 'date_full', header: 'Full Date', render: (r) => r.date_full },
        { key: 'day', header: 'Day', render: (r) => r.day },
        { key: 'month', header: 'Month', render: (r) => r.month },
        { key: 'month_name', header: 'Month Name', render: (r) => r.month_name || '—' },
        { key: 'quarter', header: 'Quarter', render: (r) => r.quarter },
        { key: 'year', header: 'Year', render: (r) => r.year },
      ]}
      listQuery={dimDateHooks.useList()}
    />
  );
}
