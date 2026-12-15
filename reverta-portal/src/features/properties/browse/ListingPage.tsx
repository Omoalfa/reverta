import { Check, SearchX, ShieldCheck, WifiOff } from 'lucide-react'
import { Link, useLocation, useParams } from 'react-router'

import { ApiError } from '../../../api/client'
import type { Property } from '../../../api/types'
import { EmptyState } from '../../../components/EmptyState'
import { formatDate, label } from '../../../lib/format'
import { useProperty } from '../api'
import { FactsCard, PropertyDetail, PropertyDetailSkeleton } from '../PropertyDetail'

// A listing in full, as a developer weighing a proposal sees it.
export function ListingPage() {
  const property = useProperty(Number(useParams().id))
  // Back to the search the developer came from, filters and all.
  const search = (useLocation().state as { search?: string } | null)?.search ?? ''
  const back = `/dev/properties${search}`

  if (property.isPending) return <PropertyDetailSkeleton />
  // A failed refresh keeps showing what loaded, unless the listing has since closed.
  const gone = property.error instanceof ApiError && property.error.status < 500
  if (gone || !property.data) {
    return (
      <EmptyState
        icon={gone ? SearchX : WifiOff}
        title={gone ? 'This property isn’t available' : 'The property didn’t load'}
        action={
          gone ? (
            <Link to={back} className="rv-btn">
              Browse properties
            </Link>
          ) : (
            <button type="button" className="rv-btn" onClick={() => property.refetch()}>
              Try again
            </button>
          )
        }
      >
        {gone
          ? 'It may be in a deal already, or its title may be back under review.'
          : 'Check your connection and try again.'}
      </EmptyState>
    )
  }

  return <Listing property={property.data} back={back} />
}

function Listing({ property, back }: { property: Property; back: string }) {
  return (
    <PropertyDetail
      property={property}
      back={{ to: back, label: 'Browse properties' }}
      aside={
        <>
          <FactsCard property={property} wantedLabel="Owner wants">
            <div className="flex flex-col gap-2">
              {/* Proposals are the next phase; until then the button says what's coming. */}
              <button type="button" disabled aria-describedby="propose-note" className="rv-btn rv-btn-primary h-11 justify-center">
                Submit proposal
              </button>
              <p id="propose-note" className="text-center text-body-sm text-ink-muted">
                Proposals open soon.
              </p>
            </div>
          </FactsCard>
          <TitleCheck property={property} />
        </>
      }
      terms={{ title: 'What the owner hopes for', empty: 'The owner hasn’t named any terms. Propose what works for you.' }}
    />
  )
}

function TitleCheck({ property }: { property: Property }) {
  return (
    <div className="flex flex-col gap-3 rounded-md border border-line bg-surface p-5">
      <h3 className="flex items-center gap-2 text-label">
        <ShieldCheck size={20} strokeWidth={1.5} aria-hidden="true" className="text-success" />
        Title verified{property.title_reviewed_at && ` on ${formatDate(property.title_reviewed_at)}`}
      </h3>
      {property.document_types.length > 0 && (
        <>
          <p className="text-body-sm text-ink-muted">Documents Reverta checked:</p>
          <ul className="flex flex-col gap-1.5 text-body-sm">
            {property.document_types.map((type) => (
              <li key={type} className="flex items-center gap-2">
                <Check size={16} strokeWidth={2} aria-hidden="true" className="shrink-0 text-success" />
                {label(type)}
              </li>
            ))}
          </ul>
        </>
      )}
      <p className="text-body-sm text-ink-muted">The files stay private to the owner and Reverta.</p>
    </div>
  )
}
