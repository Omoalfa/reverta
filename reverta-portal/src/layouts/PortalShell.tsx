import { useEffect } from 'react'
import { NavLink, Outlet, ScrollRestoration, useLocation, useMatches, type Location } from 'react-router'

import markUrl from '../assets/reverta-mark.svg'
import { Logo } from '../components/Logo'
import { useAuth } from '../features/auth/auth'
import { AvatarMenu } from './AvatarMenu'
import { navigation } from './navigation'
import { NotificationBell } from './NotificationBell'

// The page title comes from the matched route's handle, a string or a function of the location,
// so the top bar and the browser tab always agree.
function usePageTitle() {
  const matches = useMatches()
  const location = useLocation()
  const title = (matches.at(-1)?.handle as { title?: string | ((location: Location) => string) } | undefined)?.title
  return typeof title === 'function' ? title(location) : (title ?? '')
}

// Desktop: a sidebar with the role's navigation. Mobile: a bottom tab bar. Both: a top bar with the page
// title, the notifications bell and the account menu.
export function PortalShell() {
  const { user } = useAuth()
  const title = usePageTitle()

  useEffect(() => {
    document.title = title ? `${title} · Reverta` : 'Reverta'
  }, [title])

  if (!user) return null
  const items = navigation[user.role]

  return (
    <div className="min-h-svh md:grid md:grid-cols-[240px_1fr] print:block">
      <ScrollRestoration />
      <a
        href="#content"
        className="sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50 focus:rounded-sm focus:bg-surface focus:p-3"
      >
        Skip to content
      </a>

      <aside className="sticky top-0 hidden h-svh flex-col gap-8 border-r border-line bg-surface px-4 py-6 md:flex print:hidden">
        <div className="px-3">
          <Logo className="w-32" />
        </div>
        <nav aria-label="Main" className="flex flex-col gap-1">
          {items.map(({ label, to, icon: Icon }) => (
            <NavLink
              key={to}
              to={to}
              className="flex min-h-11 items-center gap-3 rounded-sm px-3 text-label text-ink hover:bg-primary-soft aria-[current=page]:bg-primary-soft aria-[current=page]:text-primary [&[aria-current=page]_svg]:text-primary"
            >
              <Icon size={20} strokeWidth={1.5} aria-hidden="true" className="text-ink-muted" />
              {label}
            </NavLink>
          ))}
        </nav>
      </aside>

      <div className="flex min-w-0 flex-col">
        <header className="sticky top-0 z-20 border-b border-line bg-bg/95 backdrop-blur print:hidden">
          <div className="mx-auto flex h-16 max-w-[1200px] items-center gap-3 px-4 md:px-8">
            <img src={markUrl} alt="" className="size-8 md:hidden" />
            <h1 className="min-w-0 flex-1 truncate text-h4 md:text-h3">{title}</h1>
            <NotificationBell />
            <AvatarMenu user={user} />
          </div>
        </header>

        <main id="content" className="mx-auto w-full max-w-[1200px] flex-1 px-4 pt-6 pb-28 md:px-8 md:pb-12 print:max-w-none print:p-0">
          <Outlet />
        </main>
      </div>

      <nav
        aria-label="Main"
        className="fixed inset-x-0 bottom-0 z-20 flex border-t border-line bg-surface pb-[env(safe-area-inset-bottom)] md:hidden print:hidden"
      >
        {items.map(({ label, short, to, icon: Icon }) => (
          <NavLink
            key={to}
            to={to}
            className="flex min-h-14 flex-1 flex-col items-center justify-center gap-1 text-caption text-ink-muted aria-[current=page]:text-primary"
          >
            <Icon size={24} strokeWidth={1.5} aria-hidden="true" />
            {short ?? label}
          </NavLink>
        ))}
      </nav>
    </div>
  )
}
