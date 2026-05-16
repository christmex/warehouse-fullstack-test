import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useCreateItem, useItem, useUpdateItem } from '@/hooks/useItems';
import { Spinner } from '@/components/Skeleton';
import { useToast } from '@/components/Toast';
import { ApiError } from '@/services/api';
import type { ItemInput } from '@/types/api';

const EMPTY: ItemInput = { sku: '', name: '', category: '', unit: '' };

type Errors = Partial<Record<keyof ItemInput, string>>;

function validate(values: ItemInput): Errors {
  const errs: Errors = {};
  if (!values.sku.trim()) errs.sku = 'SKU is required';
  if (!values.name.trim()) errs.name = 'Name is required';
  if (!values.category.trim()) errs.category = 'Category is required';
  if (!values.unit.trim()) errs.unit = 'Unit is required';
  return errs;
}

export default function ItemFormPage() {
  const { id } = useParams<{ id: string }>();
  const isEdit = Boolean(id);
  const navigate = useNavigate();
  const toast = useToast();

  const itemQuery = useItem(id);
  const createMut = useCreateItem();
  const updateMut = useUpdateItem(id ?? '');

  const [values, setValues] = useState<ItemInput>(EMPTY);
  const [errors, setErrors] = useState<Errors>({});

  useEffect(() => {
    const it = itemQuery.data?.data;
    if (isEdit && it) {
      setValues({ sku: it.sku, name: it.name, category: it.category, unit: it.unit });
    }
  }, [isEdit, itemQuery.data]);

  const isLoading = isEdit && itemQuery.isLoading;
  const submitting = createMut.isPending || updateMut.isPending;

  const handleChange = (field: keyof ItemInput, v: string) => {
    setValues((prev) => ({ ...prev, [field]: v }));
    setErrors((prev) => ({ ...prev, [field]: undefined }));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const errs = validate(values);
    if (Object.keys(errs).length > 0) {
      setErrors(errs);
      return;
    }
    const onError = (err: unknown) => {
      if (err instanceof ApiError) {
        const fieldErrs: Errors = {};
        for (const fe of err.fieldErrors) {
          fieldErrs[fe.field as keyof ItemInput] = fe.reason;
        }
        setErrors(fieldErrs);
        toast.push(err.message, 'error');
      } else {
        toast.push('Unexpected error', 'error');
      }
    };
    if (isEdit) {
      updateMut.mutate(values, {
        onSuccess: () => {
          toast.push('Item updated', 'success');
          navigate('/items');
        },
        onError,
      });
    } else {
      createMut.mutate(values, {
        onSuccess: () => {
          toast.push('Item created', 'success');
          navigate('/items');
        },
        onError,
      });
    }
  };

  return (
    <section className="space-y-4">
      <div>
        <Link to="/items" className="text-sm text-slate-500 hover:text-slate-900">
          ← Back to items
        </Link>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight">
          {isEdit ? 'Edit item' : 'New item'}
        </h1>
      </div>

      {isLoading ? (
        <div className="card p-6">
          <Spinner />
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="card max-w-xl space-y-4 p-6" noValidate>
          <Field
            label="SKU"
            name="sku"
            value={values.sku}
            error={errors.sku}
            onChange={(v) => handleChange('sku', v)}
            placeholder="SKU-001"
          />
          <Field
            label="Name"
            name="name"
            value={values.name}
            error={errors.name}
            onChange={(v) => handleChange('name', v)}
            placeholder="Widget A"
          />
          <Field
            label="Category"
            name="category"
            value={values.category}
            error={errors.category}
            onChange={(v) => handleChange('category', v)}
            placeholder="electronics"
          />
          <Field
            label="Unit"
            name="unit"
            value={values.unit}
            error={errors.unit}
            onChange={(v) => handleChange('unit', v)}
            placeholder="pcs"
          />

          <div className="flex items-center justify-end gap-2 pt-2">
            <Link to="/items" className="btn-ghost">
              Cancel
            </Link>
            <button type="submit" className="btn-primary" disabled={submitting}>
              {submitting && (
                <span className="mr-2">
                  <Spinner />
                </span>
              )}
              {isEdit ? 'Save changes' : 'Create item'}
            </button>
          </div>
        </form>
      )}
    </section>
  );
}

interface FieldProps {
  label: string;
  name: string;
  value: string;
  error?: string;
  placeholder?: string;
  onChange: (v: string) => void;
}

function Field({ label, name, value, error, placeholder, onChange }: FieldProps) {
  return (
    <div>
      <label className="label" htmlFor={name}>
        {label}
      </label>
      <input
        id={name}
        name={name}
        className={'input ' + (error ? 'border-rose-400 focus:border-rose-500 focus:ring-rose-500' : '')}
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChange(e.target.value)}
      />
      {error && <p className="mt-1 text-xs text-rose-600">{error}</p>}
    </div>
  );
}
