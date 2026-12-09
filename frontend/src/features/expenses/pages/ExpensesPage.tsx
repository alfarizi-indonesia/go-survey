/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create expenses management page using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { expensesHooks } from '../hooks/useExpenses';
import type { Expense, ExpensePayload } from '../types/expenses.types';

export function ExpensesPage() {
  return (
    <ResourceCrudPage<Expense, ExpensePayload>
      title="Expenses"
      description="Manage master expense categories"
      endpointLabel="/api/v1/expenses"
      getId={(row) => row.expense_id}
      columns={[
        { key: 'expense_id', header: 'ID', render: (r) => r.expense_id },
        { key: 'name', header: 'Name', render: (r) => <strong>{r.name}</strong> },
        { key: 'created_at', header: 'Created At', render: (r) => r.created_at || '—' },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[{ name: 'name', label: 'Expense Name', type: 'text', required: true }]}
      toFormValues={(row) => ({ name: row?.name ?? '' })}
      fromFormValues={(values, mode) => ({
        name: String(values.name ?? ''),
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={expensesHooks.useList()}
      createMutation={expensesHooks.useCreate()}
      updateMutation={expensesHooks.useUpdate()}
      amendMutation={expensesHooks.useAmend()}
      deleteMutation={expensesHooks.useDelete()}
    />
  );
}
