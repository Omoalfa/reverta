import { ArrowLeft } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'

import type { Property } from '../../api/types'
import { Skeleton } from '../../components/Skeleton'
import { StatusBadge } from '../../components/StatusBadge'
import { formatDate, formatNumber, label } from '../../lib/format'
import { Gallery } from './Gallery'
import { Cover, Location } from './PropertySummary'

// A property in full. The owner's page and the developer's share this layout and differ in what they put in it:
// `notice` goes above the photos, `aside` beside them, and `children` after the text.
export function PropertyDetail({
  property,
  back,
  action,
  notice,
  noPhotos,
  aside,
  terms,
  children,
}: {
  property: Property
  back: { to: string; label: string }
  action?: ReactNode
  notice?: ReactNode
  noPhotos?: ReactNode
  aside: ReactNode
  terms: { title: string; empty: string }
  children?: ReactNode
}) {
  return (
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={back.to} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          {back.label}
        </Link>
        <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
          <div className="flex min-w-0 flex-col gap-2">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <h2 className="text-h3 wrap-anywhere md:text-h2">{property.title}</h2>
              <StatusBadge value={property.title_status} prefix="Title" />
              {property.status !== 'listed' && <StatusBadge value={property.status} />}
            </div>
            <Location property={property} />
          </div>
          {action}
        </div>
      </header>

      {notice}

      {/* On mobile the facts come between the photos and the text; on desktop they stay beside both. */}
      <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:grid-rows-[auto_1fr] md:gap-8">
        {property.photos.length > 0 ? (
          <Gallery photos={property.photos} title={property.title} />
        ) : (
          <div className="relative overflow-hidden rounded-md border border-line">
            <Cover property={property} />
            {noPhotos && <div className="absolute inset-x-0 bottom-6 flex justify-center">{noPhotos}</div>}
          </div>
        )}

        <aside aria-label="Key facts" className="md:col-start-2 md:row-span-2 md:row-start-1">
          <div className="flex flex-col gap-4 md:sticky md:top-22">{aside}</div>
        </aside>

        <div className="flex min-w-0 flex-col gap-8 md:col-start-1">
          <Section title="About the property">
            <Prose>{property.description}</Prose>
          </Section>
          {property.existing_structure && (
            <Section title="On the site now">
              <Prose>{property.existing_structure}</Prose>
            </Section>
          )}
          <Section title={terms.title}>
            <Prose>{property.desired_terms ?? terms.empty}</Prose>
          </Section>
          {children}
        </div>
      </div>
    </article>
  )
}

export function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-h4">{title}</h3>
      {children}
    </section>
  )
}

function Prose({ children }: { children: string }) {
  return <p className="max-w-prose text-body whitespace-pre-line wrap-anywhere">{children}</p>
}

// The facts card beside the photos. `children` follow the list.
export function FactsCard({
  property,
  viewer,
  children,
}: {
  property: Property
  viewer: 'owner' | 'developer'
  children?: ReactNode
}) {
  const count = property.proposals_count ?? 0
  // An owner's count leaves out proposals they've sent back for changes; a developer's has every open one.
  const proposals = viewer === 'owner' ? `${count || 'None'} waiting for you` : count ? `${formatNumber(count)} open` : 'None yet'
  const facts = [
    ['Plot size', `${formatNumber(property.plot_size_sqm)} m²`],
    ['On the site', label(property.site_condition)],
    [viewer === 'owner' ? 'You want' : 'Owner wants', label(property.development_type)],
    ['Intended use', label(property.intended_use)],
    ['Listed', formatDate(property.created_at)],
    ['Proposals', proposals],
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
      {children}
    </div>
  )
}

export function PropertyDetailSkeleton() {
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
        </div>
      </div>
    </div>
  )
}
