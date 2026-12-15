import { Link, useLocation } from 'react-router'

import type { Property } from '../../../api/types'
import { StatusBadge } from '../../../components/StatusBadge'
import { formatDate } from '../../../lib/format'
import { Cover, Facts, Location } from '../PropertySummary'

// One listing in a developer's search: what it is, what the owner wants, and the deal they hope for.
export function ListingCard({ property }: { property: Property }) {
  const { search } = useLocation()

  return (
    <article className="relative flex w-full flex-col overflow-hidden rounded-md border border-line bg-surface transition-colors hover:border-primary has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-(--focus-ring)">
      <Cover property={property}>
        <StatusBadge value={property.title_status} prefix="Title" />
      </Cover>

      <div className="flex flex-1 flex-col gap-3 p-4 md:p-5">
        <div className="flex flex-col gap-1">
          <h2 className="text-h4 wrap-anywhere">
            {/* The link covers the whole card. It carries the search, so the listing can lead back to it. */}
            <Link to={`/dev/properties/${property.id}`} state={{ search }} className="after:absolute after:inset-0 focus:outline-none">
              {property.title}
            </Link>
          </h2>
          <Location property={property} />
        </div>
        <Facts property={property} showUse />

        <div className="mt-auto flex flex-col gap-1 border-t border-line pt-3 text-body-sm">
          <p className="line-clamp-2 wrap-anywhere">
            {property.desired_terms ? (
              <>
                <span className="text-label">Owner’s terms: </span>
                {property.desired_terms}
              </>
            ) : (
              <span className="text-ink-muted">The owner is open to proposals on terms.</span>
            )}
          </p>
          <p className="text-caption text-ink-muted rv-figure">Listed {formatDate(property.created_at)}</p>
        </div>
      </div>
    </article>
  )
}
