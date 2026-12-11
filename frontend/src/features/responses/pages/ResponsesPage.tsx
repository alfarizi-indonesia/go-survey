/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create responses management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Replace Respondent ID and Question ID inputs with Respondent, Questionnaire, and dependent Question dropdowns in ResponsesPage
import { useMemo } from 'react';
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { questionnairesHooks } from '@/features/questionnaires/hooks/useQuestionnaires';
import { questionsHooks } from '@/features/questions/hooks/useQuestions';
import type { Question } from '@/features/questions/types/questions.types';
import { respondentsHooks } from '@/features/respondents/hooks/useRespondents';
import { responsesHooks } from '../hooks/useResponses';
import type { SurveyResponse, SurveyResponsePayload } from '../types/responses.types';

function parseNullableInt(val: string | boolean | undefined): number | null {
  const s = String(val ?? '').trim();
  if (!s) return null;
  const n = Number(s);
  return Number.isNaN(n) ? null : n;
}

export function ResponsesPage() {
  const respondentsQuery = respondentsHooks.useList();
  const questionnairesQuery = questionnairesHooks.useList();
  const questionsQuery = questionsHooks.useList();

  const respondentMap = useMemo(() => {
    const map = new Map<number, string>();
    for (const r of respondentsQuery.data ?? []) {
      map.set(r.respondent_id, r.name);
    }
    return map;
  }, [respondentsQuery.data]);

  const questionnaireMap = useMemo(() => {
    const map = new Map<number, string>();
    for (const q of questionnairesQuery.data ?? []) {
      map.set(q.questionnaire_id, q.subject);
    }
    return map;
  }, [questionnairesQuery.data]);

  const questionMap = useMemo(() => {
    const map = new Map<number, Question>();
    for (const q of questionsQuery.data ?? []) {
      map.set(q.question_id, q);
    }
    return map;
  }, [questionsQuery.data]);

  const respondentOptions = useMemo(
    () =>
      (respondentsQuery.data ?? []).map((r) => ({
        value: String(r.respondent_id),
        label: r.name,
      })),
    [respondentsQuery.data],
  );

  const questionnaireOptions = useMemo(
    () =>
      (questionnairesQuery.data ?? []).map((q) => ({
        value: String(q.questionnaire_id),
        label: q.subject,
      })),
    [questionnairesQuery.data],
  );

  return (
    <ResourceCrudPage<SurveyResponse, SurveyResponsePayload>
      title="Responses"
      description="Manage respondent answers to survey questions"
      endpointLabel="/api/v1/responses"
      getId={(row) => row.respon_id}
      columns={[
        { key: 'respon_id', header: 'ID', render: (r) => r.respon_id },
        {
          key: 'respondent',
          header: 'Respondent',
          render: (r) => respondentMap.get(r.respondent_id) ?? `#${r.respondent_id}`,
        },
        {
          key: 'questionnaire',
          header: 'Questionnaire',
          render: (r) => {
            const q = questionMap.get(r.question_id);
            if (!q) return '—';
            return questionnaireMap.get(q.questionnaire_id) ?? `#${q.questionnaire_id}`;
          },
        },
        {
          key: 'question',
          header: 'Question',
          render: (r) => questionMap.get(r.question_id)?.question ?? `#${r.question_id}`,
        },
        { key: 'answer', header: 'Answer', render: (r) => <strong>{r.answer}</strong> },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[
        {
          name: 'respondent_id',
          label: 'Respondent',
          type: 'select',
          required: true,
          alwaysSelect: true,
          placeholder: '- Select Respondent -',
          options: respondentOptions,
        },
        {
          name: 'questionnaire_id',
          label: 'Questionnaire',
          type: 'select',
          required: true,
          alwaysSelect: true,
          placeholder: '- Select Questionnaire -',
          options: questionnaireOptions,
          resetFields: ['question_id'],
        },
        {
          name: 'question_id',
          label: 'Question',
          type: 'select',
          required: true,
          alwaysSelect: true,
          placeholder: '- Select Question -',
          disabled: (values) => !String(values.questionnaire_id ?? '').trim(),
          options: (values) => {
            const qId = parseNullableInt(values.questionnaire_id);
            if (qId == null) return [];
            return (questionsQuery.data ?? [])
              .filter((q) => q.questionnaire_id === qId)
              .map((q) => ({
                value: String(q.question_id),
                label: q.question,
              }));
          },
        },
        { name: 'answer', label: 'Answer', type: 'textarea', required: true },
      ]}
      toFormValues={(row) => {
        const linkedQuestion = row ? questionMap.get(row.question_id) : undefined;
        return {
          respondent_id: row ? String(row.respondent_id) : '',
          questionnaire_id: linkedQuestion ? String(linkedQuestion.questionnaire_id) : '',
          question_id: row ? String(row.question_id) : '',
          answer: row?.answer ?? '',
        };
      }}
      fromFormValues={(values, mode) => ({
        respondent_id: Number(values.respondent_id || 0),
        question_id: Number(values.question_id || 0),
        answer: String(values.answer ?? ''),
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={responsesHooks.useList()}
      createMutation={responsesHooks.useCreate()}
      updateMutation={responsesHooks.useUpdate()}
      amendMutation={responsesHooks.useAmend()}
      deleteMutation={responsesHooks.useDelete()}
    />
  );
}
