import type { ProposalTerms } from '../../api/types'
import { formatFloors, formatNaira, formatShare, plural } from '../../lib/format'
import { countOf, handoverYear, rentPeriod, unitTotal, type Viewer } from './proposal'

// A proposal's terms at a glance. Terms not filled in yet show a dash, so the form's summary can grow as the
// developer types.
export function TermsList({ terms, from, viewer = 'developer' }: { terms: Partial<ProposalTerms>; from: Date; viewer?: Viewer }) {
  const { lease_years, construction_months, units = [], owner_units = [], floors, upfront_payment_kobo, owner_share_bps } = terms
  const total = unitTotal(units)
  const ownerUnits = unitTotal(owner_units)

  const rows: [string, string | undefined][] = [
    ['Upfront payment', upfront_payment_kobo === undefined ? undefined : formatNaira(upfront_payment_kobo)],
    [viewer === 'owner' ? 'Your share of rent' : 'Owner’s share of rent', owner_share_bps === undefined ? undefined : formatShare(owner_share_bps)],
    [viewer === 'owner' ? 'Your units' : 'Owner’s units', ownerUnits ? plural(ownerUnits, 'unit') : total ? 'None' : undefined],
    ['Lease', lease_years && plural(lease_years, 'year')],
    ['Construction', construction_months && plural(construction_months, 'month')],
    ['Renting after that', rentPeriod(lease_years, construction_months)],
    ['Building', floors && formatFloors(floors)],
    ['Units', total ? plural(total, 'unit') : undefined],
  ].map(([name, value]) => [name as string, value ? String(value) : undefined])

  return (
    <div className="flex flex-col gap-4">
      <dl className="flex flex-col divide-y divide-line">
        {rows.map(([name, value]) => (
          <div key={name} className="flex justify-between gap-4 py-2.5 text-body-sm first:pt-0 last:pb-0">
            <dt className="text-ink-muted">{name}</dt>
            <dd className="text-right text-label wrap-anywhere rv-figure">{value ?? <span className="text-ink-muted">–</span>}</dd>
          </div>
        ))}
      </dl>
      {(units.length > 1 || ownerUnits > 0) && (
        <ul className="flex flex-col gap-1 text-body-sm text-ink-muted rv-figure">
          {units.map((unit, i) => (
            <li key={i} className="wrap-anywhere">
              {unit.count} × {unit.type}
              {countOf(owner_units, unit.type) > 0 && `, ${countOf(owner_units, unit.type)} for ${viewer === 'owner' ? 'you' : 'the owner'}`}
            </li>
          ))}
        </ul>
      )}
      <div className="rounded-sm bg-primary-soft p-3">
        <p className="text-body-sm text-ink">{viewer === 'owner' ? 'Back to you around' : 'Back to the owner around'}</p>
        <p className="text-h3 text-primary rv-figure">{handoverYear(from, lease_years) ?? '–'}</p>
      </div>
    </div>
  )
}
