import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useItem } from '@/hooks/useItems';
import { useLocations } from '@/hooks/useLocations';
import { useReceiveStock, useStockByItem } from '@/hooks/useStock';
import { Spinner, TableSkeleton } from '@/components/Skeleton';
import { useToast } from '@/components/Toast';
import { ApiError } from '@/services/api';

export default function ItemStockPage() {
  const { id } = useParams<{ id: string }>();
  const toast = useToast();

  const itemQuery = useItem(id);
  const stockQuery = useStockByItem(id);
  const locsQuery = useLocations();
  const receive = useReceiveStock(id ?? '');

  const item = itemQuery.data?.data;
  const stock = stockQuery.data?.data ?? [];
  const locations = locsQuery.data?.data ?? [];

  const [locationId, setLocationId] = useState('');
  const [qty, setQty] = useState<number | ''>('');
  const [formError, setFormError] = useState<string | null>(null);

  const total = stock.reduce((sum, s) => sum + s.qty, 0);

  const handleReceive = (e: React.FormEvent) => {
    e.preventDefault();
    setFormError(null);
    if (!locationId) return setFormError('Please select a location');
    if (typeof qty !== 'number' || qty <= 0)
      return setFormError('Quantity must be greater than 0');
    if (!id) return;

    receive.mutate(
      { item_id: id, location_id: locationId, qty },
      {
        onSuccess: () => {
          toast.push(`Received ${qty} unit(s)`, 'success');
          setQty('');
        },
        onError: (err) => {
          const msg = err instanceof ApiError ? err.message : 'Failed to receive stock';
          setFormError(msg);
          toast.push(msg, 'error');
        },
      },
    );
  };

  return (
    <section className="space-y-4">
      <div>
        <Link to="/items" className="text-sm text-slate-500 hover:text-slate-900">
          ← Back to items
        </Link>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight">
          {item ? (
            <>
              Stock for <span className="font-mono text-base">{item.sku}</span>
              <span className="text-slate-500"> — {item.name}</span>
            </>
          ) : (
            'Stock'
          )}
        </h1>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <div className="card md:col-span-2 overflow-hidden">
          <header className="flex items-center justify-between border-b border-slate-200 bg-slate-50 px-4 py-3">
            <h2 className="text-sm font-medium">Stock per location</h2>
            <span className="text-xs text-slate-500">
              Total: <span className="font-semibold text-slate-900">{total}</span>{' '}
              {item?.unit ?? ''}
            </span>
          </header>
          {stockQuery.isLoading ? (
            <div className="p-4">
              <TableSkeleton rows={3} />
            </div>
          ) : stock.length === 0 ? (
            <div className="p-8 text-center text-sm text-slate-500">
              No stock recorded yet. Use the form on the right to receive stock.
            </div>
          ) : (
            <table className="min-w-full divide-y divide-slate-200 text-sm">
              <thead className="text-left text-xs uppercase tracking-wider text-slate-500">
                <tr>
                  <th className="px-4 py-2">Location</th>
                  <th className="px-4 py-2">Zone</th>
                  <th className="px-4 py-2 text-right">Qty</th>
                  <th className="px-4 py-2">Last updated</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {stock.map((s) => (
                  <tr key={s.id}>
                    <td className="px-4 py-2 font-mono">{s.location_code}</td>
                    <td className="px-4 py-2">{s.location_zone}</td>
                    <td className="px-4 py-2 text-right font-medium">{s.qty}</td>
                    <td className="px-4 py-2 text-xs text-slate-500">
                      {new Date(s.updated_at).toLocaleString()}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>

        <form onSubmit={handleReceive} className="card space-y-3 p-4" noValidate>
          <h2 className="text-sm font-medium">Receive stock</h2>
          <div>
            <label className="label" htmlFor="location">
              Location
            </label>
            <select
              id="location"
              className="input"
              value={locationId}
              onChange={(e) => setLocationId(e.target.value)}
              disabled={locsQuery.isLoading}
            >
              <option value="">Select a location…</option>
              {locations.map((l) => (
                <option key={l.id} value={l.id}>
                  {l.code} · {l.zone} ({l.type})
                </option>
              ))}
            </select>
          </div>
          <div>
            <label className="label" htmlFor="qty">
              Quantity
            </label>
            <input
              id="qty"
              type="number"
              min={1}
              className="input"
              value={qty}
              onChange={(e) => {
                const v = e.target.value;
                setQty(v === '' ? '' : Number(v));
              }}
              placeholder="e.g. 10"
            />
          </div>
          {formError && <p className="text-xs text-rose-600">{formError}</p>}
          <button
            type="submit"
            className="btn-primary w-full"
            disabled={receive.isPending || !item}
          >
            {receive.isPending && (
              <span className="mr-2">
                <Spinner />
              </span>
            )}
            Receive
          </button>
          <p className="text-xs text-slate-500">
            Calls <code className="rounded bg-slate-100 px-1">POST /stock/receive</code>.
            Negative qty is rejected at both the validator and DB layers.
          </p>
        </form>
      </div>
    </section>
  );
}
