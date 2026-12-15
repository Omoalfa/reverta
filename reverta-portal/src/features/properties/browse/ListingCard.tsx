import type { Property } from '../../../api/types'
import { StatusBadge } from '../../../components/StatusBadge'
import { formatDate } from '../../../lib/format'
import { Cover, Facts, Location } from '../PropertySummary'

// One listing in a developer's search: what it is, what the owner wants, and the deal they hope for.
export function ListingCard({ property }: { property: Property }) {
  return (
    <article className="flex w-full flex-col overflow-hidden rounded-md border border-line bg-surface">
      <Cover property={property}>
        <StatusBadge value={property.title_status} prefix="Title" />
      </Cover>

      <div className="flex flex-1 flex-col gap-3 p-4 md:p-5">
        <div className="flex flex-col gap-1">
          <h2 className="text-h4 wrap-anywhere">{property.title}</h2>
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
