/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create questionnaires management page using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { questionnairesHooks } from '../hooks/useQuestionnaires';
import type { Questionnaire, QuestionnairePayload } from '../types/questionnaires.types';

export function QuestionnairesPage() {
  return (
    <ResourceCrudPage<Questionnaire, QuestionnairePayload>
      title="Questionnaires"
      description="Manage survey questionnaires and classification flags"
      endpointLabel="/api/v1/questionnaires"
      getId={(row) => row.questionnaire_id}
      columns={[
        { key: 'questionnaire_id', header: 'ID', render: (r) => r.questionnaire_id },
        { key: 'subject', header: 'Subject', render: (r) => <strong>{r.subject}</strong> },
        { key: 'description', header: 'Description', render: (r) => r.description || '—' },
        {
          key: 'flags',
          header: 'Type',
          render: (r) => (
            <div style={{ display: 'flex', gap: 4 }}>
              {r.is_commodity === 1 && <span className="badge badge-blue">Commodity</span>}
              {r.is_expense === 1 && <span className="badge badge-green">Expense</span>}
              {r.is_commodity !== 1 && r.is_expense !== 1 && (
                <span className="badge badge-gray">General</span>
              )}
            </div>
          ),
        },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[
        { name: 'subject', label: 'Subject', type: 'text', required: true },
        { name: 'description', label: 'Description', type: 'textarea' },
        { name: 'is_commodity', label: 'Includes Commodity Questions', type: 'checkbox' },
        { name: 'is_expense', label: 'Includes Expense Questions', type: 'checkbox' },
      ]}
      toFormValues={(row) => ({
        subject: row?.subject ?? '',
        description: row?.description ?? '',
        is_commodity: row?.is_commodity === 1,
        is_expense: row?.is_expense === 1,
      })}
      fromFormValues={(values, mode) => ({
        subject: String(values.subject ?? ''),
        description: String(values.description ?? ''),
        is_commodity: values.is_commodity ? 1 : 0,
        is_expense: values.is_expense ? 1 : 0,
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={questionnairesHooks.useList()}
      createMutation={questionnairesHooks.useCreate()}
      updateMutation={questionnairesHooks.useUpdate()}
      amendMutation={questionnairesHooks.useAmend()}
      deleteMutation={questionnairesHooks.useDelete()}
    />
  );
}
