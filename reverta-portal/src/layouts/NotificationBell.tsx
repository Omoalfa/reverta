import { Bell } from 'lucide-react'
import { Link } from 'react-router'

import { useUnreadCount } from '../features/notifications/api'

export function NotificationBell() {
  const unread = useUnreadCount().data ?? 0
  const text = unread === 0 ? 'Notifications' : `Notifications, ${unread} unread`

  return (
    <Link
      to="/notifications"
      aria-label={text}
      className="relative flex size-11 items-center justify-center rounded-pill text-ink-muted hover:bg-primary-soft hover:text-primary"
    >
      <Bell size={20} strokeWidth={1.5} aria-hidden="true" />
      {unread > 0 && (
        <span
          aria-hidden="true"
          className="absolute top-1 right-1 flex h-5 min-w-5 items-center justify-center rounded-pill bg-danger px-1 text-caption text-surface rv-figure"
        >
          {unread > 9 ? '9+' : unread}
        </span>
      )}
    </Link>
  )
}
