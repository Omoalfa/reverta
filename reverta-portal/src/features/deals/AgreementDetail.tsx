import { CalendarDays } from 'lucide-react'

import type { AgreementTerms } from '../../api/types'
import { formatDay, plural } from '../../lib/format'
import type { Viewer } from '../proposals/proposal'
import { addMonths, leaseEnd, partyName } from './agreement'

// One version of what the two sides are settling: the dates, the milestones and who does what.
export function AgreementDetail({
  terms: { commencement_date, milestones, responsibilities },
  leaseYears,
  viewer,
  other,
  plan = true,
}: {
  terms: AgreementTerms
  leaseYears: number
  viewer: Viewer
  other: string
  /** Off once the deal is binding, when the milestones are tracked on their own. */
  plan?: boolean
}) {
  return (
    <div className="flex flex-col gap-8">
      <section className="flex flex-col gap-3">
        <h3 className="text-h4">Commencement date</h3>
        {commencement_date ? (
          <dl className="grid gap-px overflow-hidden rounded-md border border-line bg-line sm:grid-cols-2">
            <div className="bg-surface p-4">
              <dt className="text-body-sm text-ink-muted">Lease and construction start</dt>
              <dd className="text-h4 rv-figure">{formatDay(commencement_date)}</dd>
            </div>
            <div className="bg-surface p-4">
              <dt className="text-body-sm text-ink-muted">Lease ends after {plural(leaseYears, 'year')}</dt>
              <dd className="text-h4 rv-figure">{formatDay(leaseEnd(commencement_date, leaseYears))}</dd>
            </div>
          </dl>
        ) : (
          <p className="flex items-center gap-3 rounded-md border border-dashed border-line p-4 text-body-sm text-ink-muted">
            <CalendarDays size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />
            Not chosen yet. The lease, the construction time and the milestones all count from it.
          </p>
        )}
      </section>

      {plan && (
        <section className="flex flex-col gap-3">
          <h3 className="text-h4">Milestones</h3>
          <ol className="flex flex-col divide-y divide-line rounded-md border border-line bg-surface">
            {milestones.map(({ name, month }, i) => (
              <li key={i} className="flex items-baseline justify-between gap-4 px-4 py-3">
                <span className="min-w-0 text-body wrap-anywhere">{name}</span>
                <span className="shrink-0 text-right text-label rv-figure">
                  Month {month}
                  {commencement_date && (
                    <span className="block font-normal text-body-sm text-ink-muted">{formatDay(addMonths(commencement_date, month))}</span>
                  )}
                </span>
              </li>
            ))}
          </ol>
        </section>
      )}

      <section className="flex flex-col gap-3">
        <h3 className="text-h4">Who does what</h3>
        <ul className="flex flex-col divide-y divide-line rounded-md border border-line bg-surface">
          {responsibilities.map(({ task, party }, i) => (
            <li key={i} className="flex flex-col gap-x-4 gap-y-1 px-4 py-3 sm:flex-row sm:items-baseline sm:justify-between">
              <span className="min-w-0 text-body wrap-anywhere">{task}</span>
              <span className="text-label sm:max-w-40 sm:shrink-0 sm:text-right">{partyName(party, viewer, other)}</span>
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}
