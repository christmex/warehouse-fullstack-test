import { useLocations } from '@/hooks/useLocations';
import { TableSkeleton } from '@/components/Skeleton';

export default function LocationsPage() {
  const { data, isLoading, isError, error } = useLocations();
  const locations = data?.data ?? [];

  return (
    <section className="space-y-4">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Locations</h1>
        <p className="text-sm text-slate-600">
          Storage zones / racks where stock can be received.
        </p>
      </div>

      <div className="card overflow-hidden">
        {isLoading ? (
          <div className="p-4">
            <TableSkeleton rows={3} />
          </div>
        ) : isError ? (
          <div className="p-6 text-sm text-rose-600">
            {error instanceof Error ? error.message : 'Failed to load locations'}
          </div>
        ) : locations.length === 0 ? (
          <div className="p-8 text-center text-sm text-slate-500">
            No locations configured.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-slate-200 text-sm">
              <thead className="bg-slate-50 text-left text-xs uppercase tracking-wider text-slate-500">
                <tr>
                  <th className="px-4 py-3">Code</th>
                  <th className="px-4 py-3">Zone</th>
                  <th className="px-4 py-3">Type</th>
                  <th className="px-4 py-3">ID</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {locations.map((l) => (
                  <tr key={l.id} className="hover:bg-slate-50">
                    <td className="px-4 py-3 font-mono">{l.code}</td>
                    <td className="px-4 py-3">{l.zone}</td>
                    <td className="px-4 py-3">
                      <span className="rounded-full bg-slate-100 px-2 py-0.5 text-xs">
                        {l.type}
                      </span>
                    </td>
                    <td className="px-4 py-3 font-mono text-xs text-slate-500">{l.id}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </section>
  );
}
