import { ArrowLeft, Check, SearchX, ShieldCheck, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link, useLocation, useParams } from 'react-router'

import { ApiError } from '../../../api/client'
import type { Property } from '../../../api/types'
import { EmptyState } from '../../../components/EmptyState'
import { Skeleton } from '../../../components/Skeleton'
import { StatusBadge } from '../../../components/StatusBadge'
import { formatDate, formatNumber, label } from '../../../lib/format'
import { useProperty } from '../api'
import { Cover, Location } from '../PropertySummary'
import { Gallery } from './Gallery'

// A listing in full, as a developer weighing a proposal sees it.
export function ListingPage() {
  const property = useProperty(Number(useParams().id))
  // Back to the search the developer came from, filters and all.
  const search = (useLocation().state as { search?: string } | null)?.search ?? ''
  const back = `/dev/properties${search}`

  if (property.isPending) return <ListingSkeleton />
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
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={back} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          Browse properties
        </Link>
        <div className="flex flex-col gap-2">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
            <h2 className="text-h3 wrap-anywhere md:text-h2">{property.title}</h2>
            <StatusBadge value={property.title_status} prefix="Title" />
          </div>
          <Location property={property} />
        </div>
      </header>

      {/* On mobile the facts come between the photos and the text; on desktop they stay beside both. */}
      <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:grid-rows-[auto_1fr] md:gap-8">
        {property.photos.length > 0 ? (
          <Gallery photos={property.photos} title={property.title} />
        ) : (
          <div className="overflow-hidden rounded-md border border-line">
            <Cover property={property} />
          </div>
        )}

        <aside aria-label="Key facts" className="md:col-start-2 md:row-span-2 md:row-start-1">
          <div className="flex flex-col gap-4 md:sticky md:top-22">
            <FactsCard property={property} />
            <TitleCheck property={property} />
          </div>
        </aside>

        <div className="flex min-w-0 flex-col gap-8 md:col-start-1">
          <Section title="About the property">{property.description}</Section>
          {property.existing_structure && <Section title="On the site now">{property.existing_structure}</Section>}
          <Section title="What the owner hopes for">
            {property.desired_terms ?? 'The owner hasn’t named any terms. Propose what works for you.'}
          </Section>
        </div>
      </div>
    </article>
  )
}

function FactsCard({ property }: { property: Property }) {
  const proposals = property.proposals_count ?? 0
  const facts = [
    ['Plot size', `${formatNumber(property.plot_size_sqm)} m²`],
    ['On the site', label(property.site_condition)],
    ['Owner wants', label(property.development_type)],
    ['Intended use', label(property.intended_use)],
    ['Listed', formatDate(property.created_at)],
    ['Proposals', proposals === 0 ? 'None yet' : `${formatNumber(proposals)} waiting`],
  ]

  return (
    <div className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5">
      <dl className="flex flex-col divide-y divide-line">
        {facts.map(([name, value]) => (
          <div key={name} className="flex justify-between gap-4 py-2.5 text-body-sm first:pt-0 last:pb-0">
            <dt className="text-ink-muted">{name}</dt>
            <dd className="text-right text-label rv-figure">{value}</dd>
          </div>
        ))}
      </dl>
      <div className="flex flex-col gap-2">
        {/* Proposals are the next phase; until then the button says what's coming. */}
        <button type="button" disabled aria-describedby="propose-note" className="rv-btn rv-btn-primary h-11 justify-center">
          Submit proposal
        </button>
        <p id="propose-note" className="text-center text-body-sm text-ink-muted">
          Proposals open soon.
        </p>
      </div>
    </div>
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

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-h4">{title}</h3>
      <p className="max-w-prose text-body whitespace-pre-line wrap-anywhere">{children}</p>
    </section>
  )
}

function ListingSkeleton() {
  return (
    <div role="status" aria-label="Loading the property" className="flex flex-col gap-6">
      <div className="flex flex-col gap-3">
        <Skeleton className="h-5 w-36" />
        <Skeleton className="h-9 w-2/3" />
        <Skeleton className="h-5 w-48" />
      </div>
      <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <Skeleton className="aspect-[16/10] rounded-md" />
        <div className="flex flex-col gap-4 rounded-md border border-line bg-surface p-5">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="h-5 w-full" />
          ))}
          <Skeleton className="h-11 w-full" />
        </div>
      </div>
    </div>
  )
}
