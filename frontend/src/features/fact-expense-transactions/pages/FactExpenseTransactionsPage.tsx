/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactExpenseTransactionsPage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make FactExpenseTransactionsPage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { factExpenseTransactionsHooks } from '../hooks/useFactExpenseTransactions';
import type { FactExpenseTransaction } from '../types/factExpenseTransactions.types';

export function FactExpenseTransactionsPage() {
  return (
    <ResourceCrudPage<FactExpenseTransaction>
      title="Fact Expense Transactions"
      description="View OLAP expense transactions fact table"
      endpointLabel="/api/v1/fact-expense-transactions"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => `${row.response_id}-${row.expense_sk}`}
      columns={[
        { key: 'date_key', header: 'Date Key', render: (r) => r.date_key },
        { key: 'response_id', header: 'Response ID', render: (r) => <strong>{r.response_id}</strong> },
        { key: 'expense_sk', header: 'Expense SK', render: (r) => r.expense_sk },
        { key: 'respondent_sk', header: 'Respondent SK', render: (r) => r.respondent_sk },
        { key: 'region_sk', header: 'Region SK', render: (r) => r.region_sk },
        { key: 'amount', header: 'Amount', render: (r) => r.amount },
        { key: 'response_count', header: 'Count', render: (r) => r.response_count },
      ]}
      listQuery={factExpenseTransactionsHooks.useList()}
    />
  );
}
