import { ArrowLeft, Send } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Link, Navigate, useNavigate, useParams } from 'react-router'

import { firstError } from '../../api/client'
import type { Deal } from '../../api/types'
import { Notice } from '../../components/Notice'
import { plural } from '../../lib/format'
import { LoadedDeal } from '../deals/LoadedDeal'
import { useAssignOwnerUnits } from './api'
import { formatRent, kindOf } from './unit'

export function OwnerUnitsPage() {
  return (
    <LoadedDeal id={Number(useParams().id)}>
      {(deal, viewer, other) =>
        // Nothing to choose before the building is finished, or once the choice is with the owner. The deal's page says why.
        viewer === 'developer' && deal.units.length > 0 && !deal.owner_units_submitted_at && !deal.owner_units_approved_at ? (
          <ChooseUnits deal={deal} other={other} />
        ) : (
          <Navigate to={`/deals/${deal.id}`} replace />
        )
      }
    </LoadedDeal>
  )
}

function ChooseUnits({ deal, other }: { deal: Deal; other: string }) {
  const navigate = useNavigate()
  const assign = useAssignOwnerUnits(deal.id)
  // After a return, start from the units chosen last time.
  const [chosen, setChosen] = useState(() => new Set(deal.units.filter(({ for_owner }) => for_owner).map(({ id }) => id)))
  const page = `/deals/${deal.id}`

  const groups = deal.proposal.owner_units.map(({ type, count }) => {
    const units = deal.units.filter(({ unit_type }) => kindOf(unit_type) === kindOf(type))
    return { type, count, units, picked: units.filter(({ id }) => chosen.has(id)).length }
  })
  const ready = groups.every(({ count, picked }) => count === picked)

  function toggle(id: number) {
    const next = new Set(chosen)
    if (!next.delete(id)) next.add(id)
    setChosen(next)
    if (assign.error) assign.reset()
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    if (ready) assign.mutate([...chosen], { onSuccess: () => navigate(page) })
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={page} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          Back to the deal
        </Link>
        <h2 className="text-h3 wrap-anywhere md:text-h2">Choose {other}’s units</h2>
        <p className="max-w-2xl text-body-sm text-ink-muted">
          {other} manages these and keeps all their rent. They have {plural(deal.milestone_days, 'day')} to accept or ask for others. Without an answer, your choice
          counts as accepted.
        </p>
      </header>

      {deal.owner_units_return_note && (
        <Notice tone="danger">
          {other} asked for different units: “{deal.owner_units_return_note}”
        </Notice>
      )}

      {groups.map(({ type, count, units, picked }) => (
        <fieldset key={type} className="flex flex-col gap-3 rounded-md border border-line bg-surface p-5 md:p-6">
          <legend className="sr-only">
            {type}: choose {count}
          </legend>
          <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
            <h3 className="text-h4 wrap-anywhere">{type}</h3>
            <p aria-live="polite" className={`text-body-sm rv-figure ${picked === count ? 'text-success' : 'text-ink-muted'}`}>
              {picked} of {count} chosen
            </p>
          </div>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {units.map((unit) => {
              const checked = chosen.has(unit.id)
              return (
                <label
                  key={unit.id}
                  className="flex min-h-11 cursor-pointer items-center gap-3 rounded-sm border border-line bg-surface p-3 transition-colors hover:border-primary has-checked:border-primary has-checked:bg-primary-soft has-disabled:cursor-not-allowed has-disabled:opacity-50 has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-(--focus-ring)"
                >
                  <input
                    type="checkbox"
                    checked={checked}
                    disabled={!checked && picked >= count}
                    onChange={() => toggle(unit.id)}
                    className="size-5 shrink-0 accent-(--primary)"
                  />
                  <span className="flex min-w-0 flex-col">
                    <span className="text-label wrap-anywhere">{unit.label}</span>
                    <span className="text-body-sm text-ink-muted rv-figure">{formatRent(unit)}</span>
                  </span>
                </label>
              )
            })}
          </div>
        </fieldset>
      ))}

      {assign.error && (
        <p role="alert" className="rounded-sm bg-danger-soft p-3 text-body-sm text-danger">
          {firstError(assign.error)}
        </p>
      )}
      <div className="flex flex-col gap-3 sm:flex-row">
        <button type="submit" disabled={!ready || assign.isPending} className="rv-btn rv-btn-primary h-11 justify-center">
          <Send size={20} strokeWidth={1.5} aria-hidden="true" />
          {assign.isPending ? 'Sending…' : `Send to ${other}`}
        </button>
        <Link to={page} className="rv-btn h-11 justify-center">
          Cancel
        </Link>
      </div>
    </form>
  )
}
