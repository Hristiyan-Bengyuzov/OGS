import { Navigate, Outlet, useLocation } from 'react-router'
import { useAuth } from '@/lib/auth'
import type { Role } from '@/api/types'

// Guards a group of routes. Anonymous users go to /login and come back afterwards.
export function RequireAuth({ role }: { role?: Role }) {
  const { user } = useAuth()
  const location = useLocation()
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />
  if (role && user.role !== role) return <Navigate to="/" replace />
  return <Outlet />
}
