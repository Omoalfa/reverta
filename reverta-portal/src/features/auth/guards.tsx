import { Navigate, Outlet, useLocation } from 'react-router'

import { useAuth } from './auth'

export function RequireAuth() {
  const { user, isLoading } = useAuth()
  const location = useLocation()

  if (isLoading) return <p className="p-6 text-ink-muted">Loading…</p>
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname }} />

  return <Outlet />
}

export function RequireGuest() {
  const { user, isLoading } = useAuth()

  if (isLoading) return <p className="p-6 text-ink-muted">Loading…</p>
  if (user) return <Navigate to="/" replace />

  return <Outlet />
}
