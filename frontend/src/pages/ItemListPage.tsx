import { useMemo, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useDebounce } from '@/hooks/useDebounce';
import { useDeleteItem, useItems } from '@/hooks/useItems';
import { TableSkeleton } from '@/components/Skeleton';
import { Pagination } from '@/components/Pagination';
import { ConfirmDialog } from '@/components/ConfirmDialog';
import { useToast } from '@/components/Toast';
import { ApiError } from '@/services/api';

const PAGE_SIZE = 10;

export default function ItemListPage() {
  const navigate = useNavigate();
  const toast = useToast();

  const [search, setSearch] = useState('');
  const [category, setCategory] = useState('');
  const [page, setPage] = useState(1);
  const [confirmId, setConfirmId] = useState<string | null>(null);

  const debouncedSearch = useDebounce(search, 300);

  const params = useMemo(
    () => ({
      search: debouncedSearch || undefined,
      category: category || undefined,
      page,
      limit: PAGE_SIZE,
    }),
    [debouncedSearch, category, page],
  );

  const { data, isLoading, isError, error } = useItems(params);
  const del = useDeleteItem();

  const items = data?.data ?? [];
  const meta = data?.meta;

  // Derive category list from current page for the filter dropdown.
  // (A dedicated /categories endpoint would be the production answer.)
  const categories = useMemo(() => {
    const set = new Set(items.map((i) => i.category));
    return Array.from(set).sort();
  }, [items]);

  const handleDelete = () => {
    if (!confirmId) return;
    del.mutate(confirmId, {
      onSuccess: () => {
        toast.push('Item deleted', 'success');
        setConfirmId(null);
      },
      onError: (e) => {
        toast.push(e instanceof ApiError ? e.message : 'Failed to delete', 'error');
        setConfirmId(null);
      },
    });
  };

  return (
    <section className="space-y-4">
      <div className="flex flex-col items-start justify-between gap-3 sm:flex-row sm:items-center">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Items</h1>
          <p className="text-sm text-slate-600">Master data for warehouse items.</p>
        </div>
        <Link to="/items/new" className="btn-primary">
          + New item
        </Link>
      </div>

      <div className="card p-4">
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div>
            <label className="label" htmlFor="search">
              Search
            </label>
            <input
              id="search"
              className="input"
              placeholder="SKU or name…"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                setPage(1);
              }}
            />
          </div>
          <div>
            <label className="label" htmlFor="category">
              Category
            </label>
            <select
              id="category"
              className="input"
              value={category}
              onChange={(e) => {
                setCategory(e.target.value);
                setPage(1);
              }}
            >
              <option value="">All categories</option>
              {categories.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>
          </div>
        </div>
      </div>

      <div className="card overflow-hidden">
        {isLoading ? (
          <div className="p-4">
            <TableSkeleton />
          </div>
        ) : isError ? (
          <div className="p-6 text-sm text-rose-600">
            Failed to load items: {error instanceof Error ? error.message : 'unknown error'}
          </div>
        ) : items.length === 0 ? (
          <div className="p-8 text-center text-sm text-slate-500">
            No items found. Try adjusting your filters or create a new item.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-sm">
              <thead className="bg-slate-50 text-left text-xs uppercase tracking-wider text-slate-500">
                <tr>
                  <th className="px-4 py-3">SKU</th>
                  <th className="px-4 py-3">Name</th>
                  <th className="px-4 py-3">Category</th>
                  <th className="px-4 py-3">Unit</th>
                  <th className="px-4 py-3 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {items.map((it) => (
                  <tr key={it.id} className="hover:bg-slate-50">
                    <td className="px-4 py-3 font-mono text-xs">{it.sku}</td>
                    <td className="px-4 py-3">{it.name}</td>
                    <td className="px-4 py-3">{it.category}</td>
                    <td className="px-4 py-3">{it.unit}</td>
                    <td className="px-4 py-3 text-right">
                      <div className="inline-flex gap-2">
                        <button
                          className="btn-ghost"
                          onClick={() => navigate(`/items/${it.id}/stock`)}
                        >
                          Stock
                        </button>
                        <button
                          className="btn-ghost"
                          onClick={() => navigate(`/items/${it.id}/edit`)}
                        >
                          Edit
                        </button>
                        <button
                          className="btn-ghost text-rose-600 hover:bg-rose-50"
                          onClick={() => setConfirmId(it.id)}
                        >
                          Delete
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {meta && meta.total > 0 && (
        <Pagination
          page={meta.page}
          limit={meta.limit}
          total={meta.total}
          onPageChange={setPage}
        />
      )}

      <ConfirmDialog
        open={confirmId !== null}
        title="Delete item?"
        description="This will soft-delete the item. You can re-create the SKU later."
        confirmLabel={del.isPending ? 'Deleting…' : 'Delete'}
        onConfirm={handleDelete}
        onCancel={() => setConfirmId(null)}
        loading={del.isPending}
      />
    </section>
  );
}
