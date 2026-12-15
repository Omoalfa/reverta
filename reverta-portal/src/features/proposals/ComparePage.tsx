import { ArrowLeft, Inbox, WifiOff } from 'lucide-react'
import { Link, useParams } from 'react-router'

import { ApiError } from '../../api/client'
import type { Property, Proposal } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { Skeleton } from '../../components/Skeleton'
import { useProperty } from '../properties/api'
import { isOpenToDevelopers } from '../properties/property'
import { Location } from '../properties/PropertySummary'
import { usePropertyProposals } from './api'
import { ComparisonGrid } from './ComparisonGrid'

// Every open proposal on one of the owner's properties, side by side.
export function ComparePage() {
  const id = Number(useParams().id)
  const property = useProperty(id)
  const proposals = usePropertyProposals(id)

  if (property.isPending || proposals.isPending) return <CompareSkeleton />
  if (!property.data || !proposals.data) {
    const gone = [property.error, proposals.error].some((error) => error instanceof ApiError && error.status < 500)
    return (
      <EmptyState
        icon={gone ? Inbox : WifiOff}
        title={gone ? 'We couldn’t find that listing' : 'The proposals didn’t load'}
        action={
          gone ? (
            <Link to="/owner/properties" className="rv-btn">
              Back to my properties
            </Link>
          ) : (
            <button
              type="button"
              className="rv-btn"
              onClick={() => {
                property.refetch()
                proposals.refetch()
              }}
            >
              Try again
            </button>
          )
        }
      >
        {gone ? 'It may have been removed, or the link is wrong.' : 'Check your connection and try again.'}
      </EmptyState>
    )
  }

  return <Compare property={property.data} proposals={proposals.data} />
}

function Compare({ property, proposals }: { property: Property; proposals: Proposal[] }) {
  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link
          to={`/owner/properties/${property.id}`}
          className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary"
        >
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          Back to the property
        </Link>
        <div className="flex flex-col gap-1">
          <h2 className="text-h3 wrap-anywhere">{property.title}</h2>
          <Location property={property} />
        </div>
      </header>

      {property.desired_terms && (
        <section aria-label="What you asked for" className="flex flex-col gap-1 rounded-md bg-primary-soft p-4 text-body-sm md:px-6">
          <h3 className="text-label">What you asked for</h3>
          <p className="max-w-prose whitespace-pre-line wrap-anywhere">{property.desired_terms}</p>
        </section>
      )}

      {proposals.length > 0 ? (
        <ComparisonGrid propertyId={property.id} proposals={proposals} />
      ) : (
        <EmptyState icon={Inbox} title="No open proposals">
          {isOpenToDevelopers(property)
            ? 'Developers can see your listing. You’ll get a notification when one sends a proposal.'
            : 'Developers can only send proposals while your listing is open and its title is verified.'}
        </EmptyState>
      )}
    </div>
  )
}

function CompareSkeleton() {
  return (
    <div role="status" aria-label="Loading the proposals" className="flex flex-col gap-6">
      <Skeleton className="h-5 w-36" />
      <Skeleton className="h-8 w-1/2" />
      <Skeleton className="h-20 rounded-md" />
      <Skeleton className="h-96 rounded-md" />
    </div>
  )
}
