/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create questions management page using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { questionsHooks } from '../hooks/useQuestions';
import type { Question, QuestionPayload } from '../types/questions.types';

function parseNullableInt(val: string | boolean | undefined): number | null {
  const s = String(val ?? '').trim();
  if (!s) return null;
  const n = Number(s);
  return Number.isNaN(n) ? null : n;
}

export function QuestionsPage() {
  return (
    <ResourceCrudPage<Question, QuestionPayload>
      title="Questions"
      description="Manage survey questions linked to questionnaires, commodities, or expenses"
      endpointLabel="/api/v1/questions"
      getId={(row) => row.question_id}
      columns={[
        { key: 'question_id', header: 'ID', render: (r) => r.question_id },
        { key: 'questionnaire_id', header: 'Questionnaire ID', render: (r) => r.questionnaire_id },
        { key: 'question', header: 'Question', render: (r) => <strong>{r.question}</strong> },
        { key: 'commodity_id', header: 'Commodity ID', render: (r) => r.commodity_id ?? '—' },
        { key: 'expense_id', header: 'Expense ID', render: (r) => r.expense_id ?? '—' },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[
        { name: 'questionnaire_id', label: 'Questionnaire ID', type: 'number', required: true },
        { name: 'question', label: 'Question Text', type: 'textarea', required: true },
        {
          name: 'commodity_id',
          label: 'Commodity ID (optional)',
          type: 'number',
          nullableNumber: true,
        },
        {
          name: 'expense_id',
          label: 'Expense ID (optional)',
          type: 'number',
          nullableNumber: true,
        },
      ]}
      toFormValues={(row) => ({
        questionnaire_id: row ? String(row.questionnaire_id) : '',
        question: row?.question ?? '',
        commodity_id: row?.commodity_id != null ? String(row.commodity_id) : '',
        expense_id: row?.expense_id != null ? String(row.expense_id) : '',
      })}
      fromFormValues={(values, mode) => ({
        questionnaire_id: Number(values.questionnaire_id || 0),
        question: String(values.question ?? ''),
        commodity_id: parseNullableInt(values.commodity_id),
        expense_id: parseNullableInt(values.expense_id),
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={questionsHooks.useList()}
      createMutation={questionsHooks.useCreate()}
      updateMutation={questionsHooks.useUpdate()}
      amendMutation={questionsHooks.useAmend()}
      deleteMutation={questionsHooks.useDelete()}
    />
  );
}
