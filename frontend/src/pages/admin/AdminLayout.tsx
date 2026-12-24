import { NavLink, Outlet } from 'react-router'
import { Page } from '@/components/Layout'

const nav = [
  { to: '/admin/dashboard', label: 'Dashboard' },
  { to: '/admin/catalog', label: 'Catalog' },
  { to: '/admin/moderation', label: 'Moderation' },
  { to: '/admin/refunds', label: 'Refunds' },
  { to: '/admin/users', label: 'Users' },
]

export default function AdminLayout() {
  return (
    <Page>
      <nav aria-label="Administration" className="mb-10 flex overflow-x-auto overflow-y-hidden border-b border-line [scrollbar-width:none] max-sm:justify-between sm:gap-1">
        {nav.map((n) => (
          <NavLink
            key={n.to}
            to={n.to}
            className={({ isActive }) =>
              `border-b-2 px-1 py-2.5 text-sm font-medium transition-colors sm:px-3 ${
                isActive ? 'border-accent text-ink' : 'border-transparent text-ink-2 hover:text-ink'
              }`
            }
          >
            {n.label}
          </NavLink>
        ))}
      </nav>
      <Outlet />
    </Page>
  )
}
