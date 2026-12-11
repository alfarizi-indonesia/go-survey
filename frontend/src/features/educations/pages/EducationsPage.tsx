/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create Educations management page for ref_educations table using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { educationsHooks } from '../hooks/useEducations';
import type { Education, EducationPayload } from '../types/educations.types';

export function EducationsPage() {
  return (
    <ResourceCrudPage<Education, EducationPayload>
      title="Educations"
      description="Manage master education level references (ref_educations)"
      endpointLabel="/api/v1/educations"
      getId={(row) => row.education_id}
      columns={[
        { key: 'education_id', header: 'ID', render: (r) => r.education_id },
        { key: 'name', header: 'Name', render: (r) => <strong>{r.name}</strong> },
        { key: 'description', header: 'Description', render: (r) => r.description || '—' },
        { key: 'created_at', header: 'Created At', render: (r) => r.created_at || '—' },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[
        { name: 'name', label: 'Education Name', type: 'text', required: true, placeholder: 'e.g. SMA, S1, S2' },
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
      listQuery={educationsHooks.useList()}
      createMutation={educationsHooks.useCreate()}
      updateMutation={educationsHooks.useUpdate()}
      amendMutation={educationsHooks.useAmend()}
      deleteMutation={educationsHooks.useDelete()}
    />
  );
}
