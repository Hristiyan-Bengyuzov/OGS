import { ChevronDown, LogOut } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { useAuth } from '@/lib/auth'

const customerLinks = [
  { to: '/library', label: 'Library' },
  { to: '/orders', label: 'Orders' },
  { to: '/receipts', label: 'Receipts' },
  { to: '/personal', label: 'Account' },
]

const adminLinks = [
  { to: '/admin/dashboard', label: 'Dashboard' },
  { to: '/admin/catalog', label: 'Catalog' },
  { to: '/admin/moderation', label: 'Moderation' },
  { to: '/admin/refunds', label: 'Refunds' },
  { to: '/admin/users', label: 'Users' },
  { to: '/orders', label: 'Orders' },
  { to: '/receipts', label: 'Receipts' },
  { to: '/personal', label: 'Account' },
]

export function AccountMenu() {
  const { user, isAdmin, logout } = useAuth()
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  const navigate = useNavigate()

  // Close on outside click and Escape; links close it themselves.
  useEffect(() => {
    if (!open) return
    const onDown = (e: PointerEvent) => !ref.current?.contains(e.target as Node) && setOpen(false)
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    document.addEventListener('pointerdown', onDown)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('pointerdown', onDown)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  if (!user) return null
  const links = isAdmin ? adminLinks : customerLinks
  const initials = `${user.firstName[0] ?? ''}${user.lastName[0] ?? ''}`.toUpperCase()

  return (
    <div ref={ref} className="relative">
      <button
        className="press flex h-9 items-center gap-2 rounded-full border border-line pr-2.5 pl-1 hover:border-line-strong"
        aria-expanded={open}
        aria-haspopup="menu"
        onClick={() => setOpen((v) => !v)}
      >
        <span className="flex size-7 items-center justify-center rounded-full bg-raised-2 text-xs font-semibold">
          {initials}
        </span>
        <span className="hidden max-w-32 truncate text-sm sm:inline">{user.firstName}</span>
        <ChevronDown className={`size-3.5 text-ink-3 transition-transform duration-200 ${open ? 'rotate-180' : ''}`} />
      </button>

      {/* Scales from its trigger corner (top right), not from the centre. */}
      <div
        role="menu"
        className={`absolute top-[calc(100%+8px)] right-0 z-50 w-56 origin-top-right rounded-[var(--radius-card)] border border-line bg-raised p-1.5 shadow-[0_12px_32px_-8px_rgb(0_0_0/0.55)] transition-[opacity,transform] duration-150 ease-[var(--ease-out)] ${
          open ? 'scale-100 opacity-100' : 'pointer-events-none scale-[0.96] opacity-0'
        }`}
      >
        <div className="px-2.5 pt-1.5 pb-2">
          <p className="truncate text-sm font-medium">
            {user.firstName} {user.lastName}
          </p>
          <p className="truncate text-xs text-ink-3">{user.email}</p>
        </div>
        <div className="my-1 h-px bg-line" />
        {links.map((l) => (
          <Link
            key={l.to}
            to={l.to}
            role="menuitem"
            tabIndex={open ? 0 : -1}
            onClick={() => setOpen(false)}
            className="block rounded-md px-2.5 py-1.5 text-sm text-ink-2 hover:bg-raised-2 hover:text-ink"
          >
            {l.label}
          </Link>
        ))}
        <div className="my-1 h-px bg-line" />
        <button
          role="menuitem"
          tabIndex={open ? 0 : -1}
          onClick={async () => {
            await logout()
            navigate('/')
          }}
          className="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-left text-sm text-ink-2 hover:bg-raised-2 hover:text-ink"
        >
          <LogOut className="size-3.5" /> Log out
        </button>
      </div>
    </div>
  )
}
