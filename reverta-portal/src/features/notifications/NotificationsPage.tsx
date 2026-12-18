import { Bell, Building2, CheckCheck, CircleAlert, CircleCheck, Clock, DoorOpen, FilePen, Handshake, HardHat, Inbox, Lock, MessageSquareText, PenLine, RotateCcw, ScanSearch, ShieldCheck, Undo2, Wallet } from 'lucide-react'
import { useState } from 'react'
import { useNavigate } from 'react-router'

import type { Notification } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { Pagination } from '../../components/Pagination'
import { Skeleton } from '../../components/Skeleton'
import { formatDate, timeAgo } from '../../lib/format'
import { useMarkAllRead, useMarkRead, useNotifications, useUnreadCount } from './api'

export function NotificationsPage() {
  const [page, setPage] = useState(1)
  const notifications = useNotifications(page)
  const unread = useUnreadCount().data ?? 0
  const markAll = useMarkAllRead()

  if (notifications.isPending) return <NotificationsSkeleton />
  if (notifications.isError) {
    return (
      <p role="alert" className="rounded-sm bg-danger-soft p-4 text-body-sm text-danger">
        Notifications didn’t load. Check your connection and refresh the page.
      </p>
    )
  }

  const { data, current_page, last_page } = notifications.data
  if (data.length === 0) {
    return (
      <EmptyState icon={Bell} title="No notifications yet">
        You’ll see title reviews, proposals and deal updates here as they happen.
      </EmptyState>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-body-sm text-ink-muted rv-figure">{unread === 0 ? 'All read' : `${unread} unread`}</p>
        <button
          type="button"
          className="rv-btn"
          onClick={() => markAll.mutate()}
          disabled={unread === 0 || markAll.isPending}
        >
          <CheckCheck size={20} strokeWidth={1.5} aria-hidden="true" />
          Mark all as read
        </button>
      </div>

      <ul className="divide-y divide-line overflow-hidden rounded-md border border-line bg-surface">
        {data.map((notification) => (
          <NotificationRow key={notification.id} notification={notification} />
        ))}
      </ul>

      <Pagination page={current_page} lastPage={last_page} onChange={setPage} />
    </div>
  )
}

function NotificationRow({ notification }: { notification: Notification }) {
  const markRead = useMarkRead()
  const navigate = useNavigate()
  const unread = notification.read_at === null

  function open() {
    if (unread) markRead.mutate(notification.id)
    if (notification.link) navigate(notification.link)
  }

  return (
    <li>
      <button
        type="button"
        onClick={open}
        className={`flex w-full items-start gap-3 px-4 py-4 text-left hover:bg-bg md:px-5 ${unread ? '' : 'text-ink-muted'}`}
      >
        <span
          aria-hidden="true"
          className={`mt-4 size-2 shrink-0 rounded-pill ${unread ? 'bg-primary' : 'bg-transparent'}`}
        />
        <TypeIcon type={notification.type} />
        <span className="flex min-w-0 flex-1 flex-col gap-1">
          <span className={unread ? 'text-label' : 'text-body-sm'}>
            {unread && <span className="sr-only">Unread: </span>}
            {notification.message}
          </span>
          <time dateTime={notification.created_at} title={formatDate(notification.created_at)} className="text-caption text-ink-muted rv-figure">
            {timeAgo(notification.created_at)}
          </time>
        </span>
      </button>
    </li>
  )
}

function NotificationsSkeleton() {
  return (
    <div role="status" aria-label="Loading notifications" className="flex flex-col gap-4">
      <Skeleton className="h-5 w-24" />
      <div className="flex flex-col divide-y divide-line rounded-md border border-line bg-surface">
        {Array.from({ length: 5 }, (_, i) => (
          <div key={i} className="flex gap-3 px-5 py-4">
            <Skeleton className="mt-4 size-2 rounded-pill" />
            <Skeleton className="size-10 rounded-pill" />
            <div className="flex flex-1 flex-col gap-2">
              <Skeleton className="h-4 w-3/4" />
              <Skeleton className="h-3 w-20" />
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

const typeIcons: Record<string, { icon: typeof Bell; tone: string }> = {
  title_verified: { icon: ShieldCheck, tone: 'bg-success-soft text-success' },
  title_rejected: { icon: CircleAlert, tone: 'bg-danger-soft text-danger' },
  proposal_received: { icon: Inbox, tone: 'bg-primary-soft text-primary' },
  proposal_revised: { icon: FilePen, tone: 'bg-primary-soft text-primary' },
  proposal_accepted: { icon: Handshake, tone: 'bg-success-soft text-success' },
  proposal_rejected: { icon: CircleAlert, tone: 'bg-danger-soft text-danger' },
  agreement_revised: { icon: FilePen, tone: 'bg-primary-soft text-primary' },
  agreement_agreed: { icon: Handshake, tone: 'bg-success-soft text-success' },
  upfront_paid: { icon: Lock, tone: 'bg-escrow-soft text-escrow' },
  owner_signed: { icon: PenLine, tone: 'bg-primary-soft text-primary' },
  owner_unsigned: { icon: Undo2, tone: 'bg-warning-soft text-warning' },
  copy_reported: { icon: CircleAlert, tone: 'bg-warning-soft text-warning' },
  copy_reviewed: { icon: ScanSearch, tone: 'bg-primary-soft text-primary' },
  owner_units_assigned: { icon: DoorOpen, tone: 'bg-primary-soft text-primary' },
  owner_units_reminder: { icon: Clock, tone: 'bg-warning-soft text-warning' },
  owner_units_returned: { icon: RotateCcw, tone: 'bg-warning-soft text-warning' },
  owner_units_approved: { icon: CircleCheck, tone: 'bg-success-soft text-success' },
  milestone_submitted: { icon: HardHat, tone: 'bg-primary-soft text-primary' },
  milestone_reminder: { icon: Clock, tone: 'bg-warning-soft text-warning' },
  milestone_returned: { icon: RotateCcw, tone: 'bg-warning-soft text-warning' },
  milestone_approved: { icon: CircleCheck, tone: 'bg-success-soft text-success' },
  building_ready: { icon: Building2, tone: 'bg-success-soft text-success' },
  deal_bound: { icon: Handshake, tone: 'bg-success-soft text-success' },
  dispute_closed: { icon: ShieldCheck, tone: 'bg-success-soft text-success' },
  payment_reversed: { icon: CircleAlert, tone: 'bg-danger-soft text-danger' },
  wallet_credited: { icon: Wallet, tone: 'bg-success-soft text-success' },
  talks_ended: { icon: CircleAlert, tone: 'bg-warning-soft text-warning' },
  proposal_changes_requested: { icon: MessageSquareText, tone: 'bg-warning-soft text-warning' },
}

function TypeIcon({ type }: { type: string }) {
  const { icon: Icon, tone } = typeIcons[type] ?? { icon: Bell, tone: 'bg-primary-soft text-primary' }
  return (
    <span aria-hidden="true" className={`grid size-10 shrink-0 place-items-center rounded-pill ${tone}`}>
      <Icon size={20} strokeWidth={1.5} />
    </span>
  )
}
