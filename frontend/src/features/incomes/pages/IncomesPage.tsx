/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create Incomes management page for ref_incomes table using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { incomesHooks } from '../hooks/useIncomes';
import type { Income, IncomePayload } from '../types/incomes.types';

export function IncomesPage() {
  return (
    <ResourceCrudPage<Income, IncomePayload>
      title="Incomes"
      description="Manage master income bracket references (ref_incomes)"
      endpointLabel="/api/v1/incomes"
      getId={(row) => row.income_id}
      columns={[
        { key: 'income_id', header: 'ID', render: (r) => r.income_id },
        { key: 'name', header: 'Name', render: (r) => <strong>{r.name}</strong> },
        { key: 'description', header: 'Description', render: (r) => r.description || '—' },
        { key: 'created_at', header: 'Created At', render: (r) => r.created_at || '—' },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[
        { name: 'name', label: 'Income Bracket Name', type: 'text', required: true, placeholder: 'e.g. < 5jt, 5-10jt' },
        { name: 'description', label: 'Description', type: 'textarea' },
      ]}
      toFormValues={(row) => ({
        name: row?.name ?? '',
        description: row?.description ?? '',
      })}
      fromFormValues={(values, mode) => ({
        name: String(values.name ?? ''),
        description: String(values.description ?? ''),
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={incomesHooks.useList()}
      createMutation={incomesHooks.useCreate()}
      updateMutation={incomesHooks.useUpdate()}
      amendMutation={incomesHooks.useAmend()}
      deleteMutation={incomesHooks.useDelete()}
    />
  );
}
