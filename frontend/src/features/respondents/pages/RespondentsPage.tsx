/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create respondents management page using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { respondentsHooks } from '../hooks/useRespondents';
import type { Respondent, RespondentPayload } from '../types/respondents.types';

function parseNullableInt(val: string | boolean | undefined): number | null {
  const s = String(val ?? '').trim();
  if (!s) return null;
  const n = Number(s);
  return Number.isNaN(n) ? null : n;
}

export function RespondentsPage() {
  return (
    <ResourceCrudPage<Respondent, RespondentPayload>
      title="Respondents"
      description="Manage survey respondent profiles and demographics"
      endpointLabel="/api/v1/respondents"
      getId={(row) => row.respondent_id}
      columns={[
        { key: 'respondent_id', header: 'ID', render: (r) => r.respondent_id },
        { key: 'name', header: 'Name', render: (r) => <strong>{r.name}</strong> },
        { key: 'gender', header: 'Gender', render: (r) => r.gender || '—' },
        { key: 'education', header: 'Education', render: (r) => r.education || '—' },
        { key: 'income', header: 'Income', render: (r) => r.income || '—' },
        { key: 'region_id', header: 'Region ID', render: (r) => r.region_id ?? '—' },
        { key: 'email', header: 'Email', render: (r) => r.email || '—' },
      ]}
      fields={[
        { name: 'name', label: 'Full Name', type: 'text', required: true },
        { name: 'dob', label: 'Date of Birth', type: 'date' },
        { name: 'gender', label: 'Gender', type: 'text', placeholder: 'e.g. M / F' },
        { name: 'education', label: 'Education', type: 'text', placeholder: 'e.g. SMA / S1 / S2' },
        { name: 'income', label: 'Income Bracket', type: 'text', placeholder: 'e.g. 5-10jt' },
        { name: 'region_id', label: 'Region ID', type: 'number', nullableNumber: true },
        { name: 'phone', label: 'Phone', type: 'text' },
        { name: 'email', label: 'Email', type: 'email' },
        { name: 'address', label: 'Address', type: 'textarea' },
      ]}
      toFormValues={(row) => ({
        name: row?.name ?? '',
        dob: row?.dob ?? '',
        gender: row?.gender ?? '',
        education: row?.education ?? '',
        income: row?.income ?? '',
        region_id: row?.region_id != null ? String(row.region_id) : '',
        phone: row?.phone ?? '',
        email: row?.email ?? '',
        address: row?.address ?? '',
      })}
      fromFormValues={(values, mode) => ({
        name: String(values.name ?? ''),
        dob: String(values.dob ?? ''),
        gender: String(values.gender ?? ''),
        education: String(values.education ?? ''),
        income: String(values.income ?? ''),
        region_id: parseNullableInt(values.region_id),
        phone: String(values.phone ?? ''),
        email: String(values.email ?? ''),
        address: String(values.address ?? ''),
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={respondentsHooks.useList()}
      createMutation={respondentsHooks.useCreate()}
      updateMutation={respondentsHooks.useUpdate()}
      amendMutation={respondentsHooks.useAmend()}
      deleteMutation={respondentsHooks.useDelete()}
    />
  );
}
