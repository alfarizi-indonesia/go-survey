/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create questions management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Replace Questionnaire ID, Commodity ID, and Expense ID columns/inputs with Questionnaire and dependent Item dropdowns showing names
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Update dropdown default placeholders to - Select Questionnaire - and - Select Item -
import { useMemo } from 'react';
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { commoditiesHooks } from '@/features/commodities/hooks/useCommodities';
import { expensesHooks } from '@/features/expenses/hooks/useExpenses';
import { questionnairesHooks } from '@/features/questionnaires/hooks/useQuestionnaires';
import type { Questionnaire } from '@/features/questionnaires/types/questionnaires.types';
import { questionsHooks } from '../hooks/useQuestions';
import type { Question, QuestionPayload } from '../types/questions.types';

function parseNullableInt(val: string | boolean | undefined): number | null {
  const s = String(val ?? '').trim();
  if (!s) return null;
  const n = Number(s);
  return Number.isNaN(n) ? null : n;
}

export function QuestionsPage() {
  const questionnairesQuery = questionnairesHooks.useList();
  const commoditiesQuery = commoditiesHooks.useList();
  const expensesQuery = expensesHooks.useList();

  const questionnaireMap = useMemo(() => {
    const map = new Map<number, Questionnaire>();
    for (const q of questionnairesQuery.data ?? []) {
      map.set(q.questionnaire_id, q);
    }
    return map;
  }, [questionnairesQuery.data]);

  const commodityMap = useMemo(() => {
    const map = new Map<number, string>();
    for (const c of commoditiesQuery.data ?? []) {
      map.set(c.commodity_id, c.name);
    }
    return map;
  }, [commoditiesQuery.data]);

  const expenseMap = useMemo(() => {
    const map = new Map<number, string>();
    for (const e of expensesQuery.data ?? []) {
      map.set(e.expense_id, e.name);
    }
    return map;
  }, [expensesQuery.data]);

  const questionnaireOptions = useMemo(
    () =>
      (questionnairesQuery.data ?? []).map((q) => ({
        value: String(q.questionnaire_id),
        label: q.subject,
      })),
    [questionnairesQuery.data],
  );

  const commodityOptions = useMemo(
    () =>
      (commoditiesQuery.data ?? []).map((c) => ({
        value: String(c.commodity_id),
        label: c.name,
      })),
    [commoditiesQuery.data],
  );

  const expenseOptions = useMemo(
    () =>
      (expensesQuery.data ?? []).map((e) => ({
        value: String(e.expense_id),
        label: e.name,
      })),
    [expensesQuery.data],
  );

  return (
    <ResourceCrudPage<Question, QuestionPayload>
      title="Questions"
      description="Manage survey questions linked to questionnaires, commodities, or expenses"
      endpointLabel="/api/v1/questions"
      getId={(row) => row.question_id}
      columns={[
        { key: 'question_id', header: 'ID', render: (r) => r.question_id },
        {
          key: 'questionnaire',
          header: 'Questionnaire',
          render: (r) =>
            questionnaireMap.get(r.questionnaire_id)?.subject ?? `#${r.questionnaire_id}`,
        },
        { key: 'question', header: 'Question', render: (r) => <strong>{r.question}</strong> },
        {
          key: 'item',
          header: 'Item',
          render: (r) => {
            if (r.commodity_id != null) {
              return commodityMap.get(r.commodity_id) ?? `#${r.commodity_id}`;
            }
            if (r.expense_id != null) {
              return expenseMap.get(r.expense_id) ?? `#${r.expense_id}`;
            }
            return '—';
          },
        },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[
        {
          name: 'questionnaire_id',
          label: 'Questionnaire',
          type: 'select',
          required: true,
          alwaysSelect: true,
          placeholder: '- Select Questionnaire -',
          options: questionnaireOptions,
          resetFields: ['item_id'],
        },
        { name: 'question', label: 'Question Text', type: 'textarea', required: true },
        {
          name: 'item_id',
          label: 'Item',
          type: 'select',
          alwaysSelect: true,
          placeholder: '- Select Item -',
          disabled: (values) => !String(values.questionnaire_id ?? '').trim(),
          options: (values) => {
            const qId = parseNullableInt(values.questionnaire_id);
            if (qId == null) return [];
            const selectedQ = questionnaireMap.get(qId);
            if (selectedQ?.is_commodity === 1) return commodityOptions;
            if (selectedQ?.is_expense === 1) return expenseOptions;
            return [];
          },
        },
      ]}
      toFormValues={(row) => ({
        questionnaire_id: row ? String(row.questionnaire_id) : '',
        question: row?.question ?? '',
        item_id:
          row?.commodity_id != null
            ? String(row.commodity_id)
            : row?.expense_id != null
              ? String(row.expense_id)
              : '',
      })}
      fromFormValues={(values, mode) => {
        const questionnaireId = Number(values.questionnaire_id || 0);
        const selectedQ = questionnaireMap.get(questionnaireId);
        const itemId = parseNullableInt(values.item_id);

        return {
          questionnaire_id: questionnaireId,
          question: String(values.question ?? ''),
          commodity_id: selectedQ?.is_commodity === 1 ? itemId : null,
          expense_id: selectedQ?.is_expense === 1 ? itemId : null,
          ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
        };
      }}
      listQuery={questionsHooks.useList()}
      createMutation={questionsHooks.useCreate()}
      updateMutation={questionsHooks.useUpdate()}
      amendMutation={questionsHooks.useAmend()}
      deleteMutation={questionsHooks.useDelete()}
    />
  );
}
