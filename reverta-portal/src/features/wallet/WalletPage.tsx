import { ArrowDownLeft, ArrowUpRight, Wallet as WalletIcon, WifiOff } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'

import type { WalletEntry } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { Pagination } from '../../components/Pagination'
import { Skeleton } from '../../components/Skeleton'
import { formatDate, formatNaira } from '../../lib/format'
import { useAuth } from '../auth/auth'
import { useWallet } from './api'

export function WalletPage() {
  const [page, setPage] = useState(1)
  const { user } = useAuth()
  const wallet = useWallet(page)

  if (wallet.isPending) return <WalletSkeleton />
  if (!wallet.data) {
    return (
      <EmptyState
        icon={WifiOff}
        title="Your wallet didn’t load"
        action={
          <button type="button" className="rv-btn" onClick={() => wallet.refetch()}>
            Try again
          </button>
        }
      >
        Your money is safe. Check your connection and try again.
      </EmptyState>
    )
  }

  const { balance_kobo, entries } = wallet.data

  return (
    <div className="flex flex-col gap-8">
      <section aria-label="Balance" className="flex flex-col gap-1 rounded-md border border-line bg-surface p-5 md:p-6">
        <h2 className="text-body-sm text-ink-muted">Balance</h2>
        <p className="text-h2 rv-figure wrap-anywhere sm:text-h1">{formatNaira(balance_kobo)}</p>
        <p className="max-w-prose text-body-sm text-ink-muted">
          {balance_kobo > 0
            ? 'This money is yours. Withdrawing it to your bank account isn’t available yet.'
            : balance_kobo < 0
              ? 'You owe this to Reverta: your bank took back a payment that had already gone to the owner.'
              : 'Money held in escrow isn’t counted here. You’ll find it on its agreement.'}
        </p>
      </section>

      <section className="flex flex-col gap-4">
        <h2 className="text-h4">Money in and out</h2>
        {entries.data.length === 0 ? (
          <EmptyState icon={WalletIcon} title="Nothing here yet">
            {user?.role === 'landowner'
              ? 'When you and a developer have both signed, their upfront payment arrives here.'
              : 'If talks end after you’ve paid into escrow, your money comes back here.'}
          </EmptyState>
        ) : (
          <ul className="divide-y divide-line rounded-md border border-line bg-surface">
            {entries.data.map((entry) => (
              <Row key={entry.id} entry={entry} />
            ))}
          </ul>
        )}
        <Pagination page={entries.current_page} lastPage={entries.last_page} onChange={setPage} />
      </section>
    </div>
  )
}

const names: Record<string, string> = {
  release: 'Upfront payment',
  refund: 'Returned from escrow',
  unused_payment: 'Payment that wasn’t needed',
  reversed: 'Taken back by your bank',
}

function Row({ entry: { type, amount_kobo, deal_id, property, created_at } }: { entry: WalletEntry }) {
  const incoming = amount_kobo > 0
  const Icon = incoming ? ArrowDownLeft : ArrowUpRight

  return (
    <li className="flex items-start gap-3 px-4 py-4 md:px-5">
      <span aria-hidden="true" className={`grid size-10 shrink-0 place-items-center rounded-pill ${incoming ? 'bg-success-soft text-success' : 'bg-primary-soft text-primary'}`}>
        <Icon size={20} strokeWidth={1.5} />
      </span>
      <div className="flex min-w-0 flex-1 flex-wrap items-start justify-between gap-x-6 gap-y-1">
        <div className="flex min-w-0 flex-col gap-1">
          <p className="text-label">{names[type] ?? (incoming ? 'Money in' : 'Money out')}</p>
          <Link to={`/deals/${deal_id}`} className="text-body-sm text-ink-muted wrap-anywhere hover:text-primary hover:underline">
            {property}
          </Link>
          <time dateTime={created_at} className="text-caption text-ink-muted rv-figure">
            {formatDate(created_at)}
          </time>
        </div>
        <p className={`text-label rv-figure ${incoming ? 'text-success' : ''}`}>
          {incoming ? '+' : '−'}
          {formatNaira(Math.abs(amount_kobo))}
        </p>
      </div>
    </li>
  )
}

function WalletSkeleton() {
  return (
    <div role="status" aria-label="Loading your wallet" className="flex flex-col gap-8">
      <Skeleton className="h-32 rounded-md" />
      <div className="flex flex-col gap-4">
        <Skeleton className="h-6 w-40" />
        <Skeleton className="h-48 rounded-md" />
      </div>
    </div>
  )
}
