/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create responses management page using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { responsesHooks } from '../hooks/useResponses';
import type { SurveyResponse, SurveyResponsePayload } from '../types/responses.types';

export function ResponsesPage() {
  return (
    <ResourceCrudPage<SurveyResponse, SurveyResponsePayload>
      title="Responses"
      description="Manage respondent answers to survey questions"
      endpointLabel="/api/v1/responses"
      getId={(row) => row.respon_id}
      columns={[
        { key: 'respon_id', header: 'ID', render: (r) => r.respon_id },
        { key: 'respondent_id', header: 'Respondent ID', render: (r) => r.respondent_id },
        { key: 'question_id', header: 'Question ID', render: (r) => r.question_id },
        { key: 'answer', header: 'Answer', render: (r) => <strong>{r.answer}</strong> },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[
        { name: 'respondent_id', label: 'Respondent ID', type: 'number', required: true },
        { name: 'question_id', label: 'Question ID', type: 'number', required: true },
        { name: 'answer', label: 'Answer', type: 'textarea', required: true },
      ]}
      toFormValues={(row) => ({
        respondent_id: row ? String(row.respondent_id) : '',
        question_id: row ? String(row.question_id) : '',
        answer: row?.answer ?? '',
      })}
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
