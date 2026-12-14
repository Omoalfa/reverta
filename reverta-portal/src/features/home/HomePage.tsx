import logo from '../../assets/reverta-logo.svg'
import { useAuth, useLogout } from '../auth/auth'

const roleLabel = { landowner: 'Landowner', developer: 'Developer' }

// A placeholder until the owner and developer dashboards are built.
export function HomePage() {
  const { user } = useAuth()
  const logout = useLogout()
  if (!user) return null

  return (
    <div className="mx-auto flex min-h-svh max-w-[1200px] flex-col gap-8 px-6 py-6">
      <header className="flex items-center justify-between">
        <img src={logo} alt="Reverta" className="w-28" />
        <button type="button" className="rv-btn rv-btn-ghost" onClick={() => logout.mutate()} disabled={logout.isPending}>
          Log out
        </button>
      </header>

      <main className="flex flex-col gap-2">
        <h1 className="font-display text-[38px] leading-[44px] font-bold tracking-[-0.02em]">Welcome, {user.name}</h1>
        <p className="text-ink-muted">
          {roleLabel[user.role]} · {user.email}
        </p>
      </main>
    </div>
  )
}
