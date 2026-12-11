/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create DimExpensePage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make DimExpensePage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { dimExpenseHooks } from '../hooks/useDimExpense';
import type { DimExpense } from '../types/dimExpense.types';

export function DimExpensePage() {
  return (
    <ResourceCrudPage<DimExpense>
      title="Dim Expense"
      description="View OLAP expense dimension"
      endpointLabel="/api/v1/dim-expense"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => row.expense_sk}
      columns={[
        { key: 'expense_sk', header: 'SK', render: (r) => r.expense_sk },
        { key: 'expense_id', header: 'Expense ID', render: (r) => r.expense_id },
        { key: 'expense_name', header: 'Expense Name', render: (r) => <strong>{r.expense_name || '—'}</strong> },
        { key: 'effective_from', header: 'Effective From', render: (r) => r.effective_from || '—' },
        { key: 'effective_to', header: 'Effective To', render: (r) => r.effective_to || '—' },
        { key: 'is_current', header: 'Current', render: (r) => <span className={`badge ${r.is_current === 1 ? 'badge-green' : 'badge-gray'}`}>{r.is_current === 1 ? 'Active' : 'Expired'}</span> },
      ]}
      listQuery={dimExpenseHooks.useList()}
    />
  );
}
