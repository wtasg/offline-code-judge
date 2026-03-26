import { NavLink, Outlet } from 'react-router-dom';

const NAV_ITEMS = [
  { to: '/admin/problems', label: 'Problems' },
  { to: '/admin/submissions', label: 'Submissions' },
  { to: '/admin/paths', label: 'Paths' },
  { to: '/admin/audit', label: 'Audit Log' },
];

export default function AdminLayout() {
  return (
    <div className="flex min-h-[calc(100vh-53px)]">
      <aside className="w-56 bg-gray-950 border-r border-gray-800 p-4">
        <h2 className="text-sm font-semibold text-gray-400 uppercase tracking-wider mb-4">Admin</h2>
        <nav className="space-y-1">
          {NAV_ITEMS.map(item => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) =>
                `block px-3 py-2 rounded text-sm no-underline ${
                  isActive ? 'bg-violet-600 text-white' : 'text-gray-400 hover:text-white hover:bg-gray-800'
                }`
              }
            >
              {item.label}
            </NavLink>
          ))}
        </nav>
      </aside>
      <div className="flex-1 overflow-auto">
        <Outlet />
      </div>
    </div>
  );
}
