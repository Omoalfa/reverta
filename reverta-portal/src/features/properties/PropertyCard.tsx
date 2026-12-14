import { Building2, CircleAlert, Landmark, MapPin, Ruler } from 'lucide-react'
import { Link } from 'react-router'

import type { Property } from '../../api/types'
import { StatusBadge } from '../../components/StatusBadge'
import { formatNumber, label, plural } from '../../lib/format'

// One listing in the owner's list: cover photo, where it is, what's wanted, and where it stands.
export function PropertyCard({ property }: { property: Property }) {
  const cover = property.photos[0]
  const SiteIcon = property.site_condition === 'bare_land' ? Landmark : Building2
  const editable = property.status === 'listed'

  return (
    <article
      className={`relative flex flex-col overflow-hidden rounded-md border border-line bg-surface ${
        editable ? 'transition-colors hover:border-primary has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-(--focus-ring)' : ''
      }`}
    >
      <div className="relative aspect-[16/10] bg-primary-soft">
        {cover ? (
          <img src={cover.url} alt="" loading="lazy" className="size-full object-cover" />
        ) : (
          <div className="flex size-full items-center justify-center text-primary">
            <SiteIcon size={40} strokeWidth={1.5} aria-hidden="true" />
          </div>
        )}
        <div className="absolute top-3 left-3 flex flex-wrap gap-2">
          <StatusBadge value={property.title_status} prefix="Title" />
          {property.status !== 'listed' && <StatusBadge value={property.status} />}
        </div>
      </div>

      <div className="flex flex-1 flex-col gap-3 p-4 md:p-5">
        <div className="flex flex-col gap-1">
          <h2 className="text-h4">
            {editable ? (
              // The link covers the whole card, so the card is one target.
              <Link to={`/owner/properties/${property.id}/edit`} className="after:absolute after:inset-0 focus:outline-none">
                {property.title}
              </Link>
            ) : (
              property.title
            )}
          </h2>
          <p className="flex items-center gap-1 text-body-sm text-ink-muted">
            <MapPin size={16} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />
            {property.area}, {property.city}, {property.state}
          </p>
        </div>

        <dl className="flex flex-wrap gap-x-4 gap-y-1 text-body-sm">
          <div className="flex items-center gap-1">
            <dt className="sr-only">Plot size</dt>
            <Ruler size={16} strokeWidth={1.5} aria-hidden="true" className="text-ink-muted" />
            <dd className="rv-figure">{formatNumber(property.plot_size_sqm)} m²</dd>
          </div>
          <div className="flex items-center gap-1">
            <dt className="sr-only">Wanted</dt>
            <SiteIcon size={16} strokeWidth={1.5} aria-hidden="true" className="text-ink-muted" />
            <dd>{label(property.development_type)}</dd>
          </div>
        </dl>

        {property.title_status === 'rejected' && property.title_note && (
          <div className="flex gap-2 rounded-sm bg-danger-soft p-3 text-body-sm">
            <CircleAlert size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-danger" />
            <p>
              <span className="text-label">What to fix: </span>
              {property.title_note}
            </p>
          </div>
        )}

        <p className="mt-auto border-t border-line pt-3 text-body-sm text-ink-muted">
          <Standing property={property} />
        </p>
      </div>
    </article>
  )
}

// The one line that says what happens next for this listing.
function Standing({ property }: { property: Property }) {
  if (property.status !== 'listed') return <>In a deal. The listing can no longer be edited.</>
  if (property.title_status === 'pending' && !property.documents?.length) {
    return <span className="text-label text-warning">Add your title documents so Reverta can check the title.</span>
  }
  if (property.title_status === 'pending') return <>Reverta is checking the title. Developers see it once verified.</>
  if (property.title_status === 'rejected') return <>Hidden from developers until the title is fixed.</>

  const waiting = property.proposals_count ?? 0
  if (waiting === 0) return <>Open to developers. No proposals yet.</>

  return <span className="text-label text-primary rv-figure">{plural(waiting, 'proposal')} waiting for you</span>
}
