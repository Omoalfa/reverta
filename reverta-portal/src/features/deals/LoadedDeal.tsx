import { FileX, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'

import { ApiError } from '../../api/client'
import type { Deal } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { Skeleton } from '../../components/Skeleton'
import { useAuth } from '../auth/auth'
import type { Viewer } from '../proposals/proposal'
import { useDeal } from './api'

// Loads a deal for one of its two sides. `other` is the name of whoever is on the other side.
export function LoadedDeal({ id, children }: { id: number; children: (deal: Deal, viewer: Viewer, other: string) => ReactNode }) {
  const { user } = useAuth()
  const deal = useDeal(id)

  if (deal.isPending) return <DealSkeleton />
  if (deal.data) {
    const { owner, developer } = deal.data
    return user?.id === owner.id ? children(deal.data, 'owner', developer.name) : children(deal.data, 'developer', owner.name)
  }

  const gone = deal.error instanceof ApiError && deal.error.status < 500

  return (
    <EmptyState
      icon={gone ? FileX : WifiOff}
      title={gone ? 'We couldn’t find this agreement' : 'The agreement didn’t load'}
      action={
        gone ? (
          <Link to="/" className="rv-btn">
            Go to the start
          </Link>
        ) : (
          <button type="button" className="rv-btn" onClick={() => deal.refetch()}>
            Try again
          </button>
        )
      }
    >
      {gone ? 'The link may be wrong, or the agreement isn’t yours to see.' : 'Check your connection and try again.'}
    </EmptyState>
  )
}

function DealSkeleton() {
  return (
    <div role="status" aria-label="Loading the agreement" className="flex flex-col gap-6">
      <Skeleton className="h-5 w-28" />
      <Skeleton className="h-9 w-1/2" />
      <Skeleton className="h-14 rounded-md" />
      <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <Skeleton className="h-96 rounded-md" />
        <Skeleton className="h-80 rounded-md" />
      </div>
    </div>
  )
}
