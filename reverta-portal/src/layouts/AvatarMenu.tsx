import { LogOut } from 'lucide-react'
import { useEffect, useId, useRef, useState } from 'react'

import type { User } from '../api/types'
import { useLogout } from '../features/auth/auth'
import { label } from '../lib/format'

function initials(name: string) {
  return name
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('')
}

export function AvatarMenu({ user }: { user: User }) {
  const [open, setOpen] = useState(false)
  const menuId = useId()
  const root = useRef<HTMLDivElement>(null)
  const logout = useLogout()

  useEffect(() => {
    if (!open) return
    const close = (event: MouseEvent | KeyboardEvent) => {
      if (event instanceof KeyboardEvent ? event.key === 'Escape' : !root.current?.contains(event.target as Node)) {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', close)
    document.addEventListener('keydown', close)
    return () => {
      document.removeEventListener('mousedown', close)
      document.removeEventListener('keydown', close)
    }
  }, [open])

  return (
    <div ref={root} className="relative">
      <button
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        onClick={() => setOpen((value) => !value)}
        className="flex size-11 items-center justify-center rounded-pill bg-primary-soft text-label text-primary"
      >
        <span aria-hidden="true">{initials(user.name)}</span>
        <span className="sr-only">Account menu for {user.name}</span>
      </button>

      {open && (
        <div
          id={menuId}
          role="menu"
          className="absolute right-0 z-30 mt-2 flex w-64 flex-col gap-3 rounded-md border border-line bg-surface p-4 shadow-overlay"
        >
          <div className="flex flex-col gap-1">
            <span className="text-label">{user.name}</span>
            <span className="truncate text-body-sm text-ink-muted">{user.email}</span>
            <span className="rv-badge rv-badge-primary mt-1 self-start">{label(user.role)}</span>
          </div>
          <button
            type="button"
            role="menuitem"
            onClick={() => logout.mutate()}
            disabled={logout.isPending}
            className="rv-btn rv-btn-ghost -mx-4 justify-start text-ink"
          >
            <LogOut size={20} strokeWidth={1.5} aria-hidden="true" className="text-ink-muted" />
            Log out
          </button>
        </div>
      )}
    </div>
  )
}
