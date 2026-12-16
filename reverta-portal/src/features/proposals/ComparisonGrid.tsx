import type { ReactNode } from 'react'
import { Link } from 'react-router'

import type { Proposal, UnitGroup } from '../../api/types'
import { formatDate, formatFloors, formatNaira, formatNumber, formatShare, plural } from '../../lib/format'
import { handoverYear, sentAt, unitTotal } from './proposal'
import { ProposalBadge } from './ProposalBadge'

type Row = {
  name: string
  show: (proposal: Proposal) => ReactNode
  /** How good the term is for the owner; higher is better. Rows without one aren't ranked. */
  score?: (proposal: Proposal) => number
}

// The length of the lease isn't ranked: a longer one can mean a bigger building or just a longer wait.
const rows: Row[] = [
  { name: 'Upfront payment', show: (p) => formatNaira(p.upfront_payment_kobo), score: (p) => p.upfront_payment_kobo },
  { name: 'Your share of rent', show: (p) => formatShare(p.owner_share_bps), score: (p) => p.owner_share_bps },
  // Not ranked: two shops and one large flat can't be told apart by counting.
  { name: 'Your units', show: (p) => <OwnerUnits units={p.owner_units} /> },
  { name: 'Lease', show: (p) => plural(p.lease_years, 'year') },
  { name: 'Construction', show: (p) => plural(p.construction_months, 'month'), score: (p) => -p.construction_months },
  { name: 'Back to you around', show: (p) => handoverYear(new Date(sentAt(p)), p.lease_years) },
  { name: 'Building', show: (p) => formatFloors(p.floors) },
  { name: 'Units', show: (p) => plural(unitTotal(p.units), 'unit'), score: (p) => unitTotal(p.units) },
]

// One column per proposal and one row per term. The terms' names stay in view while the columns scroll.
export function ComparisonGrid({ propertyId, proposals }: { propertyId: number; proposals: Proposal[] }) {
  const comparing = proposals.length > 1
  const accepted = proposals.some((p) => p.status === 'accepted')
  const waiting = proposals.filter((p) => p.status !== 'accepted').length
  const label = 'sticky left-0 z-10 w-28 min-w-28 border-r border-line bg-surface p-3 text-left align-top text-body-sm text-ink-muted sm:w-44 sm:min-w-44 sm:p-4'
  const cell = 'min-w-48 border-line p-3 align-top not-last:border-r sm:min-w-56 sm:p-4'

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 text-body-sm text-ink-muted">
        <p className="rv-figure">{accepted ? ['The proposal you accepted', waiting > 0 && `${waiting} on hold`].filter(Boolean).join(', ') : plural(waiting, 'open proposal')}</p>
        {comparing && (
          <p className="flex items-center gap-2">
            <BestDot />
            Best offer for that term
          </p>
        )}
      </div>

      {/* Positioned, so the screen-reader text inside is clipped with the columns and can't widen the page. */}
      <div
        role="region"
        aria-label="Proposals side by side"
        tabIndex={0}
        className="relative overflow-x-auto rounded-md border border-line bg-surface focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-(--focus-ring)"
      >
        <table className="w-full border-separate border-spacing-0 [&_tbody_tr:not(:last-child)>*]:border-b [&_thead_tr>*]:border-b">
          <thead>
            <tr>
              <th scope="col" className={label}>
                Developer
              </th>
              {proposals.map((proposal) => (
                <th key={proposal.id} scope="col" className={`${cell} text-left font-normal`}>
                  <div className="flex flex-col items-start gap-2">
                    <span className="text-h4 wrap-anywhere">{proposal.developer?.name}</span>
                    <ProposalBadge status={proposal.status} viewer="owner" />
                    <span className="text-body-sm text-ink-muted rv-figure">
                      {proposal.version > 1 && `Version ${proposal.version}, `}
                      {proposal.version > 1 ? 'sent' : 'Sent'} {formatDate(sentAt(proposal))}
                    </span>
                  </div>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map(({ name, show, score }) => {
              const best = bestOf(proposals, score)
              return (
                <tr key={name}>
                  <th scope="row" className={label}>
                    {name}
                  </th>
                  {proposals.map((proposal) => (
                    <td key={proposal.id} className={`${cell} text-body rv-figure`}>
                      {best.has(proposal.id) ? (
                        <strong className="flex items-center gap-2 font-semibold">
                          <BestDot />
                          {show(proposal)}
                          <span className="sr-only">, best offer</span>
                        </strong>
                      ) : (
                        show(proposal)
                      )}
                      {name === 'Units' && (
                        <ul className="mt-1 flex flex-col text-body-sm text-ink-muted">
                          {proposal.units.map((unit) => (
                            <li key={unit.type} className="wrap-anywhere">
                              {formatNumber(unit.count)} × {unit.type}
                            </li>
                          ))}
                        </ul>
                      )}
                    </td>
                  ))}
                </tr>
              )
            })}
            <tr>
              <th scope="row" className={label}>
                Plan
              </th>
              {proposals.map((proposal) => (
                <td key={proposal.id} className={cell}>
                  <p className="line-clamp-4 text-body-sm wrap-anywhere">{proposal.development_plan}</p>
                </td>
              ))}
            </tr>
            <tr>
              <td className={label} />
              {proposals.map((proposal) => (
                <td key={proposal.id} className={cell}>
                  <Link
                    to={`/owner/properties/${propertyId}/proposals/${proposal.id}`}
                    aria-label={`Read ${proposal.developer?.name}’s proposal`}
                    className={`rv-btn h-11 w-full max-w-xs justify-center md:h-10 ${proposal.status === 'pending' ? 'rv-btn-primary' : ''}`}
                  >
                    Read proposal
                  </Link>
                </td>
              ))}
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  )
}

function OwnerUnits({ units }: { units: UnitGroup[] }) {
  if (units.length === 0) return 'None'

  return (
    <ul className="flex flex-col">
      {units.map((unit) => (
        <li key={unit.type} className="wrap-anywhere">
          {formatNumber(unit.count)} × {unit.type}
        </li>
      ))}
    </ul>
  )
}

// The proposals that share the best score. None when they all match, since then nothing sets one apart.
function bestOf(proposals: Proposal[], score: Row['score']) {
  if (!score) return new Set<number>()
  const top = Math.max(...proposals.map(score))
  const best = proposals.filter((proposal) => score(proposal) === top)

  return new Set(best.length < proposals.length ? best.map((proposal) => proposal.id) : [])
}

function BestDot() {
  return <span aria-hidden="true" className="size-2 shrink-0 rounded-pill bg-success" />
}
