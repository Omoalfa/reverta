import { Building2, Landmark, MapPin, Ruler, Target } from 'lucide-react'
import type { ReactNode } from 'react'

import type { Property } from '../../api/types'
import { formatNumber, label } from '../../lib/format'

// The parts every listing card shares, whoever is looking at it.

const siteIcons = { bare_land: Landmark, existing_building: Building2 }

export function Cover({ property, children }: { property: Property; children?: ReactNode }) {
  const cover = property.photos[0]
  const SiteIcon = siteIcons[property.site_condition]

  return (
    <div className="relative aspect-[16/10] border-b border-line bg-bg">
      {cover ? (
        // Out of the flow, so a tall photo is cropped to the cover's shape instead of stretching it.
        <img src={cover.url} alt="" loading="lazy" className="absolute inset-0 size-full object-cover" />
      ) : (
        <div className="flex size-full items-center justify-center text-primary">
          <SiteIcon size={40} strokeWidth={1.5} aria-hidden="true" />
        </div>
      )}
      <div className="absolute top-3 left-3 flex flex-wrap gap-2">{children}</div>
    </div>
  )
}

export function Location({ property }: { property: Property }) {
  return (
    <p className="flex items-center gap-1 text-body-sm text-ink-muted">
      <MapPin size={16} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />
      <span className="min-w-0 wrap-anywhere">{[property.address, property.area, property.city, property.state].filter(Boolean).join(', ')}</span>
    </p>
  )
}

export function Facts({ property, showUse = false }: { property: Property; showUse?: boolean }) {
  const facts = [
    { name: 'Plot size', value: `${formatNumber(property.plot_size_sqm)} m²`, icon: Ruler },
    { name: 'Wanted', value: label(property.development_type), icon: siteIcons[property.site_condition] },
    ...(showUse ? [{ name: 'Intended use', value: label(property.intended_use), icon: Target }] : []),
  ]

  return (
    <dl className="flex flex-wrap gap-x-4 gap-y-1 text-body-sm">
      {facts.map(({ name, value, icon: Icon }) => (
        <div key={name} className="flex items-center gap-1">
          <dt className="sr-only">{name}</dt>
          <Icon size={16} strokeWidth={1.5} aria-hidden="true" className="text-ink-muted" />
          <dd className="rv-figure">{value}</dd>
        </div>
      ))}
    </dl>
  )
}
