/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create respondents management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Update RespondentsPage to use education_id and income_id linked to ref_educations and ref_incomes
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Replace Gender text input with Gender dropdown (Male, Female) in RespondentsPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Standardize labels and default select placeholders for Gender, Education, Income, and Region dropdowns
import { useMemo } from 'react';
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { educationsHooks } from '@/features/educations/hooks/useEducations';
import { incomesHooks } from '@/features/incomes/hooks/useIncomes';
import { regionsHooks } from '@/features/regions/hooks/useRegions';
import { respondentsHooks } from '../hooks/useRespondents';
import type { Respondent, RespondentPayload } from '../types/respondents.types';

function parseNullableInt(val: string | boolean | undefined): number | null {
  const s = String(val ?? '').trim();
  if (!s) return null;
  const n = Number(s);
  return Number.isNaN(n) ? null : n;
}

export function RespondentsPage() {
  const educationsQuery = educationsHooks.useList();
  const incomesQuery = incomesHooks.useList();
  const regionsQuery = regionsHooks.useList();

  const educationMap = useMemo(() => {
    const map = new Map<number, string>();
    for (const item of educationsQuery.data ?? []) {
      map.set(item.education_id, item.name);
    }
    return map;
  }, [educationsQuery.data]);

  const incomeMap = useMemo(() => {
    const map = new Map<number, string>();
    for (const item of incomesQuery.data ?? []) {
      map.set(item.income_id, item.name);
    }
    return map;
  }, [incomesQuery.data]);

  const regionMap = useMemo(() => {
    const map = new Map<number, string>();
    for (const item of regionsQuery.data ?? []) {
      map.set(item.region_id, item.name);
    }
    return map;
  }, [regionsQuery.data]);

  const educationOptions = useMemo(
    () =>
      (educationsQuery.data ?? []).map((item) => ({
        value: String(item.education_id),
        label: `${item.education_id} - ${item.name}`,
      })),
    [educationsQuery.data],
  );

  const incomeOptions = useMemo(
    () =>
      (incomesQuery.data ?? []).map((item) => ({
        value: String(item.income_id),
        label: `${item.income_id} - ${item.name}`,
      })),
    [incomesQuery.data],
  );

  const regionOptions = useMemo(
    () =>
      (regionsQuery.data ?? []).map((item) => ({
        value: String(item.region_id),
        label: `${item.region_id} - ${item.name}`,
      })),
    [regionsQuery.data],
  );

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
        {
          key: 'education_id',
          header: 'Education',
          render: (r) =>
            r.education_id != null
              ? educationMap.get(r.education_id) ?? `#${r.education_id}`
              : '—',
        },
        {
          key: 'income_id',
          header: 'Income',
          render: (r) =>
            r.income_id != null ? incomeMap.get(r.income_id) ?? `#${r.income_id}` : '—',
        },
        {
          key: 'region_id',
          header: 'Region',
          render: (r) =>
            r.region_id != null ? regionMap.get(r.region_id) ?? `#${r.region_id}` : '—',
        },
        { key: 'email', header: 'Email', render: (r) => r.email || '—' },
      ]}
      fields={[
        { name: 'name', label: 'Full Name', type: 'text', required: true },
        { name: 'dob', label: 'Date of Birth', type: 'date' },
        {
          name: 'gender',
          label: 'Gender',
          type: 'select',
          alwaysSelect: true,
          placeholder: '- Select Gender -',
          options: [
            { value: 'Male', label: 'Male' },
            { value: 'Female', label: 'Female' },
          ],
        },
        {
          name: 'education_id',
          label: 'Education',
          type: 'select',
          alwaysSelect: true,
          nullableNumber: true,
          placeholder: '- Select Education -',
          options: educationOptions,
        },
        {
          name: 'income_id',
          label: 'Income',
          type: 'select',
          alwaysSelect: true,
          nullableNumber: true,
          placeholder: '- Select Income -',
          options: incomeOptions,
        },
        {
          name: 'region_id',
          label: 'Region',
          type: 'select',
          alwaysSelect: true,
          nullableNumber: true,
          placeholder: '- Select Region -',
          options: regionOptions,
        },
        { name: 'phone', label: 'Phone', type: 'text' },
        { name: 'email', label: 'Email', type: 'email' },
        { name: 'address', label: 'Address', type: 'textarea' },
      ]}
      toFormValues={(row) => ({
        name: row?.name ?? '',
        dob: row?.dob ?? '',
        gender: row?.gender ?? '',
        education_id: row?.education_id != null ? String(row.education_id) : '',
        income_id: row?.income_id != null ? String(row.income_id) : '',
        region_id: row?.region_id != null ? String(row.region_id) : '',
        phone: row?.phone ?? '',
        email: row?.email ?? '',
        address: row?.address ?? '',
      })}
      fromFormValues={(values, mode) => ({
        name: String(values.name ?? ''),
        dob: String(values.dob ?? ''),
        gender: String(values.gender ?? ''),
        education_id: parseNullableInt(values.education_id),
        income_id: parseNullableInt(values.income_id),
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
