import { ArrowRight } from 'lucide-react'
import { Link } from 'react-router'

import type { Proposal } from '../../api/types'

// The way on from an accepted proposal.
export function AgreementLink({ proposal }: { proposal: Proposal }) {
  if (!proposal.deal_id) return null

  return (
    <Link to={`/deals/${proposal.deal_id}`} className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10">
      Open the agreement
      <ArrowRight size={20} strokeWidth={1.5} aria-hidden="true" />
    </Link>
  )
}
