/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create reusable ResourceCrudPage component with search, table, modal CRUD/amend form, and soft-delete confirmation
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add select field type with dropdown options and numeric input fallback for reference IDs
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Support dynamic select options, disabled predicates, alwaysSelect, and dependent resetFields in ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add step prop for decimal inputs, backendHostLabel prop, and readOnly mode hiding Create/Edit/Amend/Delete controls
import { useMemo, useState, type FormEvent, type ReactNode } from 'react';
import { Pencil, Plus, RefreshCw, Trash2, Wrench, X } from 'lucide-react';
import type { UseMutationResult, UseQueryResult } from '@tanstack/react-query';
import type { SoftDeletePayload } from '@/types/audit';

export interface TableColumn<T> {
  key: string;
  header: string;
  render: (row: T) => ReactNode;
}

export type FieldType = 'text' | 'email' | 'number' | 'date' | 'textarea' | 'checkbox' | 'select';

export interface SelectOption {
  value: string;
  label: string;
}

export interface FormFieldConfig {
  name: string;
  label: string;
  type: FieldType;
  required?: boolean;
  nullableNumber?: boolean;
  placeholder?: string;
  options?: SelectOption[] | ((values: Record<string, string | boolean>) => SelectOption[]);
  disabled?: boolean | ((values: Record<string, string | boolean>) => boolean);
  alwaysSelect?: boolean;
  resetFields?: string[];
  step?: string;
}

export interface ResourceCrudPageProps<TModel, TPayload = unknown> {
  title: string;
  description: string;
  endpointLabel: string;
  backendHostLabel?: string;
  readOnly?: boolean;
  getId: (row: TModel) => number | string;
  columns: TableColumn<TModel>[];
  fields?: FormFieldConfig[];
  toFormValues?: (row?: TModel) => Record<string, string | boolean>;
  fromFormValues?: (values: Record<string, string | boolean>, mode: 'create' | 'update' | 'amend') => TPayload;
  listQuery: UseQueryResult<TModel[], Error>;
  createMutation?: UseMutationResult<TModel, Error, TPayload>;
  updateMutation?: UseMutationResult<TModel, Error, { id: number | string; payload: TPayload }>;
  amendMutation?: UseMutationResult<TModel, Error, { id: number | string; payload: TPayload }>;
  deleteMutation?: UseMutationResult<TModel, Error, { id: number | string; payload?: SoftDeletePayload }>;
}

type ModalMode = 'create' | 'update' | 'amend' | null;

export function ResourceCrudPage<TModel, TPayload = unknown>({
  title,
  description,
  endpointLabel,
  backendHostLabel = 'localhost:8080',
  readOnly = false,
  getId,
  columns,
  fields = [],
  toFormValues,
  fromFormValues,
  listQuery,
  createMutation,
  updateMutation,
  amendMutation,
  deleteMutation,
}: ResourceCrudPageProps<TModel, TPayload>) {
  const [search, setSearch] = useState('');
  const [modalMode, setModalMode] = useState<ModalMode>(null);
  const [selectedRow, setSelectedRow] = useState<TModel | undefined>(undefined);
  const [formValues, setFormValues] = useState<Record<string, string | boolean>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<TModel | null>(null);

  const rows = listQuery.data ?? [];

  const filteredRows = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return rows;
    return rows.filter((row) => JSON.stringify(row).toLowerCase().includes(q));
  }, [rows, search]);

  const openModal = (mode: Exclude<ModalMode, null>, row?: TModel) => {
    if (readOnly || !toFormValues) return;
    setFormError(null);
    setModalMode(mode);
    setSelectedRow(row);
    setFormValues(toFormValues(row));
  };

  const closeModal = () => {
    setModalMode(null);
    setSelectedRow(undefined);
    setFormError(null);
  };

  const isSubmitting = Boolean(
    createMutation?.isPending || updateMutation?.isPending || amendMutation?.isPending,
  );

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (readOnly || !modalMode || !fromFormValues) return;
    setFormError(null);

    try {
      const payload = fromFormValues(formValues, modalMode);
      if (modalMode === 'create' && createMutation) {
        await createMutation.mutateAsync(payload);
      } else if (modalMode === 'update' && selectedRow && updateMutation) {
        await updateMutation.mutateAsync({ id: getId(selectedRow), payload });
      } else if (modalMode === 'amend' && selectedRow && amendMutation) {
        await amendMutation.mutateAsync({ id: getId(selectedRow), payload });
      }
      closeModal();
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Operation failed');
    }
  };

  const handleConfirmDelete = async () => {
    if (readOnly || !deleteTarget || !deleteMutation) return;
    try {
      await deleteMutation.mutateAsync({
        id: getId(deleteTarget),
        payload: { deleted_by: 'web-admin', updated_by: 'web-admin' },
      });
      setDeleteTarget(null);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Delete failed');
    }
  };

  return (
    <div>
      <div className="page-header">
        <div>
          <h2>{title}</h2>
          <p>
            {description}
            {/* — <code>{endpointLabel}</code> */}
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => listQuery.refetch()}
            disabled={listQuery.isFetching}
          >
            <RefreshCw size={15} />
            Refresh
          </button>
          {!readOnly && (
            <button type="button" className="btn btn-primary" onClick={() => openModal('create')}>
              <Plus size={15} />
              Create
            </button>
          )}
        </div>
      </div>

      {listQuery.isError && (
        <div className="alert alert-error">
          <strong>Failed to load data:</strong> {listQuery.error.message}. Ensure the Go backend is
          running on <code>{backendHostLabel}</code> and exposes <code>{endpointLabel}</code>.
        </div>
      )}

      <div className="toolbar">
        <input
          type="search"
          className="search-input"
          placeholder={`Search ${title.toLowerCase()}...`}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
        <span style={{ fontSize: '0.82rem', color: 'var(--text-muted)' }}>
          Showing {filteredRows.length} of {rows.length} record(s)
        </span>
      </div>

      <div className="card">
        <div className="table-wrapper">
          {listQuery.isLoading ? (
            <div className="empty-state">Loading {title.toLowerCase()}...</div>
          ) : filteredRows.length === 0 ? (
            <div className="empty-state">No records found.</div>
          ) : (
            <table className="data-table">
              <thead>
                <tr>
                  {columns.map((col) => (
                    <th key={col.key}>{col.header}</th>
                  ))}
                  {!readOnly && <th>Actions</th>}
                </tr>
              </thead>
              <tbody>
                {filteredRows.map((row) => (
                  <tr key={String(getId(row))}>
                    {columns.map((col) => (
                      <td key={col.key}>{col.render(row)}</td>
                    ))}
                    {!readOnly && (
                      <td>
                        <div className="actions-cell">
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            title="Update (PUT)"
                            onClick={() => openModal('update', row)}
                          >
                            <Pencil size={13} />
                            Edit
                          </button>
                          <button
                            type="button"
                            className="btn btn-secondary btn-sm"
                            title="Amend (PATCH)"
                            onClick={() => openModal('amend', row)}
                          >
                            <Wrench size={13} />
                            Amend
                          </button>
                          <button
                            type="button"
                            className="btn btn-danger btn-sm"
                            title="Soft-Delete (DELETE)"
                            onClick={() => setDeleteTarget(row)}
                          >
                            <Trash2 size={13} />
                            Delete
                          </button>
                        </div>
                      </td>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>

      {!readOnly && modalMode && (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <div className="modal">
            <div className="modal-header">
              <h3>
                {modalMode === 'create'
                  ? `Create ${title}`
                  : modalMode === 'update'
                    ? `Update ${title} #${selectedRow ? getId(selectedRow) : ''}`
                    : `Amend ${title} #${selectedRow ? getId(selectedRow) : ''}`}
              </h3>
              <button type="button" className="btn btn-secondary btn-sm" onClick={closeModal}>
                <X size={14} />
              </button>
            </div>
            <form onSubmit={handleSubmit}>
              <div className="modal-body">
                {formError && <div className="alert alert-error">{formError}</div>}

                {fields.map((field) => {
                  const val = formValues[field.name];
                  const isDisabled =
                    typeof field.disabled === 'function'
                      ? field.disabled(formValues)
                      : Boolean(field.disabled);
                  const resolvedOptions =
                    typeof field.options === 'function'
                      ? field.options(formValues)
                      : field.options;

                  const handleChangeValue = (nextVal: string | boolean) => {
                    setFormValues((prev) => {
                      const updated: Record<string, string | boolean> = {
                        ...prev,
                        [field.name]: nextVal,
                      };
                      if (field.resetFields) {
                        for (const dep of field.resetFields) {
                          updated[dep] = '';
                        }
                      }
                      return updated;
                    });
                  };

                  if (field.type === 'checkbox') {
                    return (
                      <div key={field.name} className="form-field form-field-checkbox">
                        <input
                          id={`field-${field.name}`}
                          type="checkbox"
                          disabled={isDisabled}
                          checked={Boolean(val)}
                          onChange={(e) => handleChangeValue(e.target.checked)}
                        />
                        <label htmlFor={`field-${field.name}`}>{field.label}</label>
                      </div>
                    );
                  }

                  const renderSelect =
                    field.type === 'select' &&
                    (field.alwaysSelect || isDisabled || (resolvedOptions && resolvedOptions.length > 0));

                  return (
                    <div key={field.name} className="form-field">
                      <label htmlFor={`field-${field.name}`}>
                        {field.label}
                        {field.required ? ' *' : ''}
                      </label>
                      {renderSelect ? (
                        <select
                          id={`field-${field.name}`}
                          disabled={isDisabled}
                          required={field.required && !isDisabled && modalMode !== 'amend'}
                          value={typeof val === 'string' ? val : ''}
                          onChange={(e) => handleChangeValue(e.target.value)}
                        >
                          <option value="">{field.placeholder || '-- Select --'}</option>
                          {(resolvedOptions ?? []).map((opt) => (
                            <option key={opt.value} value={opt.value}>
                              {opt.label}
                            </option>
                          ))}
                        </select>
                      ) : field.type === 'textarea' ? (
                        <textarea
                          id={`field-${field.name}`}
                          rows={3}
                          disabled={isDisabled}
                          required={field.required && !isDisabled && modalMode !== 'amend'}
                          placeholder={field.placeholder}
                          value={typeof val === 'string' ? val : ''}
                          onChange={(e) => handleChangeValue(e.target.value)}
                        />
                      ) : (
                        <input
                          id={`field-${field.name}`}
                          type={field.type === 'select' ? 'number' : field.type}
                          step={field.step}
                          disabled={isDisabled}
                          required={field.required && !isDisabled && modalMode !== 'amend'}
                          placeholder={field.placeholder}
                          value={typeof val === 'string' ? val : ''}
                          onChange={(e) => handleChangeValue(e.target.value)}
                        />
                      )}
                    </div>
                  );
                })}
              </div>
              <div className="modal-footer">
                <button type="button" className="btn btn-secondary" onClick={closeModal}>
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={isSubmitting}>
                  {isSubmitting ? 'Saving...' : 'Save'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {!readOnly && deleteTarget && (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <div className="modal" style={{ width: 420 }}>
            <div className="modal-header">
              <h3>Confirm Soft Delete</h3>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => setDeleteTarget(null)}
              >
                <X size={14} />
              </button>
            </div>
            <div className="modal-body">
              <p style={{ margin: 0, fontSize: '0.9rem' }}>
                Soft-delete record <strong>#{getId(deleteTarget)}</strong> from{' '}
                <strong>{title}</strong>?
              </p>
            </div>
            <div className="modal-footer">
              <button
                type="button"
                className="btn btn-secondary"
                onClick={() => setDeleteTarget(null)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="btn btn-danger"
                onClick={handleConfirmDelete}
                disabled={Boolean(deleteMutation?.isPending)}
              >
                {deleteMutation?.isPending ? 'Deleting...' : 'Delete'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
