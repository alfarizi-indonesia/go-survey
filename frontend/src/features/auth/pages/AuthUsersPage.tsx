/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create auth management page using ResourceCrudPage
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { authHooks } from '../hooks/useAuthUsers';
import type { AuthUser, AuthUserPayload } from '../types/auth.types';

export function AuthUsersPage() {
  return (
    <ResourceCrudPage<AuthUser, AuthUserPayload>
      title="Auth Users"
      description="Manage system user accounts"
      endpointLabel="/api/v1/auth"
      getId={(row) => row.user_id}
      columns={[
        { key: 'user_id', header: 'ID', render: (r) => r.user_id },
        { key: 'user_name', header: 'Username', render: (r) => <strong>{r.user_name}</strong> },
        { key: 'full_name', header: 'Full Name', render: (r) => r.full_name },
        { key: 'email', header: 'Email', render: (r) => r.email || '—' },
        { key: 'updated_at', header: 'Updated At', render: (r) => r.updated_at || '—' },
      ]}
      fields={[
        { name: 'user_name', label: 'Username', type: 'text', required: true },
        { name: 'full_name', label: 'Full Name', type: 'text', required: true },
        { name: 'email', label: 'Email', type: 'email' },
      ]}
      toFormValues={(row) => ({
        user_name: row?.user_name ?? '',
        full_name: row?.full_name ?? '',
        email: row?.email ?? '',
      })}
      fromFormValues={(values, mode) => ({
        user_name: String(values.user_name ?? ''),
        full_name: String(values.full_name ?? ''),
        email: String(values.email ?? ''),
        ...(mode === 'create' ? { created_by: 'web-admin' } : { updated_by: 'web-admin' }),
      })}
      listQuery={authHooks.useList()}
      createMutation={authHooks.useCreate()}
      updateMutation={authHooks.useUpdate()}
      amendMutation={authHooks.useAmend()}
      deleteMutation={authHooks.useDelete()}
    />
  );
}
