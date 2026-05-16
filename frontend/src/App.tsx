import { Link, NavLink, Outlet } from 'react-router-dom';

const navItemClass = ({ isActive }: { isActive: boolean }) =>
  'rounded-md px-3 py-1.5 transition ' +
  (isActive ? 'bg-slate-900 text-white' : 'text-slate-600 hover:text-slate-900');

export default function App() {
  return (
    <div className="min-h-screen">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-4">
          <Link to="/items" className="text-lg font-semibold tracking-tight">
            Warehouse <span className="text-slate-500">Dashboard</span>
          </Link>
          <nav className="flex items-center gap-1 text-sm">
            <NavLink to="/items" className={navItemClass}>
              Items
            </NavLink>
            <NavLink to="/locations" className={navItemClass}>
              Locations
            </NavLink>
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  );
}
