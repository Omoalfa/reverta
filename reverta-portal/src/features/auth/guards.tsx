import { Navigate, Outlet, useLocation } from 'react-router'

import type { Role } from '../../api/types'
import { homeFor } from '../../layouts/navigation'
import { useAuth } from './auth'

function Loading() {
  return (
    <div role="status" className="flex min-h-svh items-center justify-center text-body-sm text-ink-muted">
      Loading…
    </div>
  )
}

export function RequireAuth() {
  const { user, isLoading } = useAuth()
  const location = useLocation()

  if (isLoading) return <Loading />
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname }} />

  return <Outlet />
}

export function RequireGuest() {
  const { user, isLoading } = useAuth()

  if (isLoading) return <Loading />
  if (user) return <Navigate to="/" replace />

  return <Outlet />
}

// Sends a user who opens another role's section to their own home.
export function RequireRole({ role }: { role: Role }) {
  const { user } = useAuth()
  if (user && user.role !== role) return <Navigate to={homeFor[user.role]} replace />

  return <Outlet />
}

export function RoleHome() {
  const { user } = useAuth()

  return <Navigate to={user ? homeFor[user.role] : '/login'} replace />
}
