/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeExpenseTransactionsPage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make CubeExpenseTransactionsPage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { cubeExpenseTransactionsHooks } from '../hooks/useCubeExpenseTransactions';
import type { CubeExpenseTransaction } from '../types/cubeExpenseTransactions.types';

export function CubeExpenseTransactionsPage() {
  return (
    <ResourceCrudPage<CubeExpenseTransaction>
      title="Cube Expense Transactions"
      description="View OLAP monthly expense transactions cube"
      endpointLabel="/api/v1/cube-expense-transactions"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => `${row.year_month}-${row.region_sk}-${row.expense_sk}-${row.demographic_sk}`}
      columns={[
        { key: 'year_month', header: 'Year-Month', render: (r) => <strong>{r.year_month}</strong> },
        { key: 'region_name', header: 'Region', render: (r) => r.region_name || `#${r.region_sk}` },
        { key: 'expense_name', header: 'Expense', render: (r) => r.expense_name || `#${r.expense_sk}` },
        { key: 'gender', header: 'Gender', render: (r) => r.gender || '—' },
        { key: 'education_name', header: 'Education', render: (r) => r.education_name || '—' },
        { key: 'income_name', header: 'Income', render: (r) => r.income_name || '—' },
        { key: 'avg_amount', header: 'Avg Amount', render: (r) => r.avg_amount },
        { key: 'response_total', header: 'Responses', render: (r) => r.response_total },
      ]}
      listQuery={cubeExpenseTransactionsHooks.useList()}
    />
  );
}
