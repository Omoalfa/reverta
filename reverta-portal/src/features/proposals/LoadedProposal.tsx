import { FileX, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router'

import { ApiError } from '../../api/client'
import type { Property, Proposal } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { useProposal } from './api'

// Loads the proposal in the URL, which always comes with its property.
export function LoadedProposal({
  skeleton,
  children,
}: {
  skeleton: ReactNode
  children: (proposal: Proposal, property: Property) => ReactNode
}) {
  const proposal = useProposal(Number(useParams().id))

  if (proposal.isPending) return skeleton
  if (proposal.data?.property) return children(proposal.data, proposal.data.property)

  const gone = proposal.error instanceof ApiError && proposal.error.status < 500

  return (
    <EmptyState
      icon={gone ? FileX : WifiOff}
      title={gone ? 'We couldn’t find this proposal' : 'The proposal didn’t load'}
      action={
        gone ? (
          <Link to="/dev/proposals" className="rv-btn">
            My proposals
          </Link>
        ) : (
          <button type="button" className="rv-btn" onClick={() => proposal.refetch()}>
            Try again
          </button>
        )
      }
    >
      {gone ? 'The link may be wrong, or the proposal isn’t yours.' : 'Check your connection and try again.'}
    </EmptyState>
  )
}
