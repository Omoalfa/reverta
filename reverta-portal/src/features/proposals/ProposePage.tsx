import { Navigate, useLocation, useNavigate } from 'react-router'

import type { Property } from '../../api/types'
import { Skeleton } from '../../components/Skeleton'
import { OpenListing } from '../properties/browse/OpenListing'
import { useSubmitProposal } from './api'
import { ProposalForm } from './ProposalForm'

export function ProposePage() {
  return <OpenListing skeleton={<ProposeSkeleton />}>{(property) => <Propose property={property} />}</OpenListing>
}

function Propose({ property }: { property: Property }) {
  const { state } = useLocation()
  const navigate = useNavigate()
  const submit = useSubmitProposal(property.id)

  // One open proposal at a time, so an existing one is revised from its own page.
  if (property.my_proposal) return <Navigate to={`/dev/proposals/${property.my_proposal.id}`} replace />

  return (
    <ProposalForm
      property={property}
      back={{ to: `/dev/properties/${property.id}`, label: 'Back to the property', state }}
      submit={submit}
      submitLabel="Submit proposal"
      onSent={(proposal) => navigate(`/dev/proposals/${proposal.id}`, { replace: true })}
    />
  )
}

export function ProposeSkeleton() {
  return (
    <div role="status" aria-label="Loading the property" className="flex flex-col gap-6">
      <Skeleton className="h-5 w-36" />
      <Skeleton className="h-8 w-1/2" />
      <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <Skeleton className="h-96 rounded-md" />
        <Skeleton className="h-80 rounded-md" />
      </div>
    </div>
  )
}
