import { ShoppingBag } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link, NavLink, Outlet, ScrollRestoration } from 'react-router'
import { useAuth } from '@/lib/auth'
import { useCart } from '@/lib/cart'
import { AccountMenu } from './AccountMenu'
import { ButtonLink } from './Button'
import { Logo } from './Logo'

const nav = [
  { to: '/games', label: 'Games' },
  { to: '/publishers', label: 'Publishers' },
  { to: '/about', label: 'About' },
]

function navClass({ isActive }: { isActive: boolean }) {
  return `rounded-md px-3 py-1.5 text-sm transition-colors ${isActive ? 'text-ink' : 'text-ink-2 hover:text-ink'}`
}

export function Layout() {
  const { user } = useAuth()
  const cart = useCart()

  return (
    <div className="flex min-h-dvh flex-col">
      <a
        href="#main"
        className="sr-only z-50 rounded bg-accent px-3 py-2 text-accent-ink focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
      >
        Skip to content
      </a>
      <header className="sticky top-0 z-40 border-b border-line bg-ground/85 backdrop-blur-md">
        <div className="mx-auto flex h-16 max-w-7xl items-center gap-6 px-5 sm:px-8">
          <Logo />
          <nav aria-label="Main" className="hidden items-center gap-1 md:flex">
            {nav.map((n) => (
              <NavLink key={n.to} to={n.to} className={navClass}>
                {n.label}
              </NavLink>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-2">
            {user?.role !== 'administrator' && (
              <Link
                to="/checkout"
                className="press relative flex size-9 items-center justify-center rounded-full text-ink-2 hover:bg-raised hover:text-ink"
                aria-label={`Cart, ${cart.items.length} items`}
              >
                <ShoppingBag className="size-[18px]" />
                {cart.items.length > 0 && (
                  <span className="tabular absolute -top-0.5 -right-0.5 flex size-4.5 items-center justify-center rounded-full bg-accent text-[10px] font-bold text-accent-ink">
                    {cart.items.length}
                  </span>
                )}
              </Link>
            )}
            {user ? (
              <AccountMenu />
            ) : (
              <>
                <ButtonLink to="/login" variant="ghost" size="sm">
                  Log in
                </ButtonLink>
                <ButtonLink to="/register" size="sm">
                  Create account
                </ButtonLink>
              </>
            )}
          </div>
        </div>
        <nav aria-label="Main" className="flex gap-1 overflow-x-auto px-3 pb-2 md:hidden">
          {nav.map((n) => (
            <NavLink key={n.to} to={n.to} className={navClass}>
              {n.label}
            </NavLink>
          ))}
        </nav>
      </header>

      <main id="main" className="flex-1">
        <Outlet />
      </main>

      <footer className="border-t border-line">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-5 py-8 text-sm text-ink-3 sm:px-8">
          <Logo />
          <p>Online Game Store. Payments by Stripe; card details never reach OGS.</p>
        </div>
      </footer>
      <ScrollRestoration />
    </div>
  )
}

// Shared page frame: same edges on every page. Narrow pages keep the same left edge as wide ones.
export function Page({ children, className = '', narrow }: { children: ReactNode; className?: string; narrow?: boolean }) {
  return (
    <div className={`mx-auto w-full max-w-7xl px-5 py-10 sm:px-8 sm:py-14 ${className}`}>
      {narrow ? <div className="max-w-3xl">{children}</div> : children}
    </div>
  )
}
