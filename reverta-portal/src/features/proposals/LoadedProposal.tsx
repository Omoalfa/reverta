import { FileX, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'

import { ApiError } from '../../api/client'
import type { Property, Proposal } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { useProposal } from './api'

// Loads a proposal, which always comes with its property.
export function LoadedProposal({
  id,
  back,
  skeleton,
  children,
}: {
  id: number
  back: { to: string; label: string }
  skeleton: ReactNode
  children: (proposal: Proposal, property: Property) => ReactNode
}) {
  const proposal = useProposal(id)

  if (proposal.isPending) return skeleton
  if (proposal.data?.property) return children(proposal.data, proposal.data.property)

  const gone = proposal.error instanceof ApiError && proposal.error.status < 500

  return (
    <EmptyState
      icon={gone ? FileX : WifiOff}
      title={gone ? 'We couldn’t find this proposal' : 'The proposal didn’t load'}
      action={
        gone ? (
          <Link to={back.to} className="rv-btn">
            {back.label}
          </Link>
        ) : (
          <button type="button" className="rv-btn" onClick={() => proposal.refetch()}>
            Try again
          </button>
        )
      }
    >
      {gone ? 'The link may be wrong, or the proposal isn’t yours to see.' : 'Check your connection and try again.'}
    </EmptyState>
  )
}
