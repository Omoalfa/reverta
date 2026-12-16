import { ArrowLeft, Building, Home, LoaderCircle, Plus, Send, Trash2 } from 'lucide-react'
import type { UseMutationResult } from '@tanstack/react-query'
import { useId, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Link } from 'react-router'

import { fieldErrors } from '../../api/client'
import type { Property, Proposal, ProposalTerms } from '../../api/types'
import { ChoiceCards, Field, TextArea, type Choice } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { Notice } from '../../components/Notice'
import { formatNumber, label } from '../../lib/format'
import { Location } from '../properties/PropertySummary'
import { Changes } from './Changes'
import { check, emptyDraft, maxUnitGroups, toDraft, toTerms, type Draft, type Errors } from './draft'
import { TermsList } from './TermsList'

const buildings: Choice<'bungalow' | 'storey'>[] = [
  { value: 'bungalow', label: 'Bungalow', detail: 'Everything on the ground floor.', icon: Home },
  { value: 'storey', label: 'Storey building', detail: 'A ground floor and at least one above.', icon: Building },
]

const commonUnits = [
  'Studio flat', '1-bed flat', '2-bed flat', '3-bed flat', '3-bed terrace', '4-bed terrace', '4-bed semi-detached duplex',
  '5-bed detached duplex', 'Boys’ quarters', 'Shop', 'Office', 'Warehouse bay',
]

const digits = (text: string, max: number) => text.replace(/\D/g, '').replace(/^0+(?=\d)/, '').slice(0, max)
const grouped = (text: string) => (text ? formatNumber(Number(text)) : '')

// The terms of a proposal, with a running summary beside them. A new proposal starts empty; a revision starts
// from the terms in `previous`, and the summary also lists what has changed since.
export function ProposalForm({
  property,
  back,
  previous,
  notice,
  submit,
  submitLabel,
  onSent,
}: {
  property: Property
  back: { to: string; label: string; state?: unknown }
  previous?: ProposalTerms
  notice?: ReactNode
  submit: UseMutationResult<Proposal, Error, ProposalTerms>
  submitLabel: string
  onSent: (proposal: Proposal) => void
}) {
  const form = useRef<HTMLFormElement>(null)
  const [today] = useState(() => new Date())

  const [draft, setDraft] = useState<Draft>(() => (previous ? toDraft(previous) : emptyDraft))
  const [checked, setChecked] = useState<Errors>({})
  const errors: Errors = { ...fieldErrors(submit.error), ...checked }
  const terms = toTerms(draft)
  const onlyTheBuilding = terms.upfront_payment_kobo === 0 && terms.owner_share_bps === 0 && terms.owner_units?.length === 0

  // Editing a field clears its error, and a server answer to what was sent before.
  function set(change: Partial<Draft>, ...keys: string[]) {
    setDraft((d) => ({ ...d, ...change }))
    setChecked(Object.fromEntries(Object.entries(errors).filter(([key]) => !keys.includes(key))))
    if (submit.error) submit.reset()
  }

  function showFirstError() {
    requestAnimationFrame(() => {
      const field = form.current?.querySelector<HTMLElement>('[aria-invalid="true"], [data-invalid] input')
      field?.focus({ preventScroll: true })
      field?.closest('div, fieldset')?.scrollIntoView({ block: 'center' })
    })
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    const problems = check(draft)
    setChecked(problems)
    if (Object.keys(problems).length) return showFirstError()

    submit.mutate(terms as ProposalTerms, {
      onSuccess: onSent,
      onError: showFirstError,
    })
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={back.to} state={back.state} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          {back.label}
        </Link>
        <div className="flex flex-col gap-1">
          <h2 className="text-h3 wrap-anywhere">{property.title}</h2>
          <Location property={property} />
        </div>
      </header>

      <form ref={form} onSubmit={onSubmit} noValidate className="grid items-start gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <div className="flex min-w-0 flex-col gap-6">
          {notice}
          <section aria-label="What the owner wants" className="flex flex-col gap-1 rounded-md bg-primary-soft p-4 text-body-sm md:px-6">
            <h3 className="text-label">
              The owner wants: {label(property.development_type).toLowerCase()}, {label(property.intended_use).toLowerCase()} use,{' '}
              {formatNumber(property.plot_size_sqm)} m²
            </h3>
            <p className="whitespace-pre-line wrap-anywhere">
              {property.desired_terms ?? 'They haven’t named any terms. Propose what works for you.'}
            </p>
          </section>

          <Section title="The building" intro="What will stand on the site when you finish.">
            <ChoiceCards
              legend="Bungalow or storey building?"
              name="building"
              choices={buildings}
              value={draft.building}
              onChange={(building) => set({ building }, 'building', 'floors')}
              errors={errors.building}
            />
            {draft.building === 'storey' && (
              <div className="sm:max-w-xs">
                <Field
                  label="How many floors?"
                  inputMode="numeric"
                  value={draft.floors}
                  onChange={(e) => set({ floors: digits(e.target.value, 3) }, 'floors')}
                  placeholder="3"
                  hint="Count the ground floor. One storey up is 2 floors."
                  errors={errors.floors}
                  className="rv-figure"
                />
              </div>
            )}
            <UnitRows units={draft.units} ownerUnits={draft.owner_units} errors={errors} set={set} />
            <TextArea
              label="Development plan"
              value={draft.development_plan}
              onChange={(e) => set({ development_plan: e.target.value }, 'development_plan')}
              maxLength={5000}
              rows={6}
              placeholder="Two blocks of flats around a shared courtyard, with shops facing the road. Borehole, solar power and parking for 16 cars."
              hint="The layout, finishes and services, and how you’ll let the units."
              errors={errors.development_plan}
            />
          </Section>

          <Section title="Time" intro="The lease covers construction and the years you let the building. When it ends, the property goes back to the owner.">
            <div className="grid gap-6 sm:grid-cols-2">
              <Field
                label="Lease length"
                inputMode="numeric"
                suffix="years"
                value={draft.lease_years}
                onChange={(e) => set({ lease_years: digits(e.target.value, 2) }, 'lease_years', 'construction_months')}
                placeholder="25"
                hint="You and the owner agree the start date later."
                errors={errors.lease_years}
                className="rv-figure"
              />
              <Field
                label="Construction time"
                inputMode="numeric"
                suffix="months"
                value={draft.construction_months}
                onChange={(e) => set({ construction_months: digits(e.target.value, 3) }, 'construction_months')}
                placeholder="18"
                hint="Part of the lease, not added to it."
                errors={errors.construction_months}
                className="rv-figure"
              />
            </div>
          </Section>

          <Section title="What the owner gets" intro="You pay for construction yourself. Offer an upfront payment, units, a share of the rent, or a mix.">
            <div className="grid gap-6 sm:grid-cols-2">
              <Field
                label="Upfront payment"
                inputMode="numeric"
                prefix="₦"
                value={grouped(draft.upfront_naira)}
                onChange={(e) => set({ upfront_naira: digits(e.target.value, 12) }, 'upfront_payment_kobo')}
                placeholder="20,000,000"
                hint="Paid into escrow, and released once you’ve both signed the agreement."
                errors={errors.upfront_payment_kobo}
                className="rv-figure"
              />
              <Field
                label="Owner’s share of rent"
                inputMode="decimal"
                suffix="%"
                value={draft.owner_share}
                onChange={(e) => {
                  // Up to two decimals, which is as fine as a share is stored.
                  if (/^\d{0,3}(\.\d{0,2})?$/.test(e.target.value)) set({ owner_share: e.target.value }, 'owner_share_bps')
                }}
                placeholder="30"
                hint="Of the rent from the units you let. Enter 0 for none."
                errors={errors.owner_share_bps}
                className="rv-figure"
              />
            </div>
            <OwnerUnits units={draft.units} ownerUnits={draft.owner_units} errors={errors} set={set} />
            <div role="status" className="empty:hidden">
              {onlyTheBuilding && (
                <Notice tone="info">
                  The owner gets nothing until the lease ends. Offers like this usually get little attention, unless the lease is
                  short. You can still send it.
                </Notice>
              )}
            </div>
          </Section>
        </div>

        <aside aria-label="Your proposal so far" className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5 md:sticky md:top-22">
          <h3 className="text-h4">Your proposal</h3>
          <TermsList terms={terms} from={today} />
          {previous && <Changes before={previous} after={terms} />}
          <FormError error={submit.error} />
          <div className="flex flex-col gap-2">
            <button type="submit" disabled={submit.isPending} className="rv-btn rv-btn-primary h-11 justify-center">
              {submit.isPending ? 'Sending…' : submitLabel}
              {submit.isPending ? (
                <LoaderCircle size={20} strokeWidth={1.5} aria-hidden="true" className="animate-spin" />
              ) : (
                <Send size={20} strokeWidth={1.5} aria-hidden="true" />
              )}
            </button>
            <p className="text-center text-body-sm text-ink-muted">The owner is told right away.</p>
          </div>
        </aside>
      </form>
    </div>
  )
}

// Rows come and go as kinds are picked, so their errors are cleared together.
const ownerUnitKeys = (ownerUnits: Draft['owner_units']) => ['owner_units', ...ownerUnits.map((_, i) => `owner_units.${i}.count`)]

type UnitsProps = {
  units: Draft['units']
  ownerUnits: Draft['owner_units']
  errors: Errors
  set: (change: Partial<Draft>, ...keys: string[]) => void
}

// Picks the owner's units from those the building will have.
function OwnerUnits({ units, ownerUnits, errors, set }: UnitsProps) {
  const named = units.filter((unit) => unit.type.trim() && Number(unit.count))

  function pick(unit: number, count: string) {
    const picked = { unit, count }
    const others = ownerUnits.filter((row) => row.unit !== unit)
    const owner_units = !Number(count)
      ? others
      : others.length < ownerUnits.length
        ? ownerUnits.map((row) => (row.unit === unit ? picked : row))
        : [...ownerUnits, picked]
    set({ owner_units }, ...ownerUnitKeys(ownerUnits))
  }

  return (
    <fieldset className="flex flex-col gap-3">
      <legend className="mb-1.5 text-label">
        Owner’s units <span className="font-normal text-ink-muted">(optional)</span>
      </legend>
      <p className="-mt-1.5 text-body-sm text-ink-muted">
        {named.length > 0
          ? 'The owner runs these and keeps all their rent. Leave a kind empty to keep it all yourself.'
          : 'Add the building’s units above, then choose which go to the owner.'}
      </p>
      {named.length > 0 && (
        <ul className="flex flex-col divide-y divide-line rounded-sm border border-line">
          {named.map(({ id, type, count }) => {
            const i = ownerUnits.findIndex((row) => row.unit === id)
            const error = errors[`owner_units.${i}.count`]?.[0]
            return (
              <li key={id} className="flex items-center justify-between gap-4 p-3">
                <label htmlFor={`owner-units-${id}`} className="min-w-0 text-body wrap-anywhere">
                  {type}
                  {error && (
                    <span id={`owner-units-${id}-error`} className="block text-body-sm text-danger">
                      {error}
                    </span>
                  )}
                </label>
                <div className="flex shrink-0 items-center gap-2 text-body-sm text-ink-muted rv-figure">
                  <input
                    id={`owner-units-${id}`}
                    inputMode="numeric"
                    value={grouped(ownerUnits[i]?.count ?? '')}
                    onChange={(e) => pick(id, digits(e.target.value, 5))}
                    placeholder="0"
                    aria-invalid={error ? true : undefined}
                    aria-describedby={error ? `owner-units-${id}-error` : undefined}
                    className="h-11 w-20 rounded-sm border border-line bg-surface px-3 text-body text-ink placeholder:text-ink-muted/60 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-(--focus-ring) aria-invalid:border-danger md:h-10"
                  />
                  of {grouped(count)}
                </div>
              </li>
            )
          })}
        </ul>
      )}
      {errors.owner_units && (
        <p role="alert" className="text-body-sm text-danger">
          {errors.owner_units[0]}
        </p>
      )}
    </fieldset>
  )
}

function UnitRows({ units, ownerUnits, errors, set }: UnitsProps) {
  const listId = useId()
  const change = (i: number, field: 'type' | 'count', value: string) =>
    set(
      { units: units.map((unit, j) => (j === i ? { ...unit, [field]: value } : unit)) },
      'units',
      `units.${i}.${field}`,
      // The owner's units are checked against these.
      ...ownerUnitKeys(ownerUnits),
    )
  // Rows shift when one goes, so every row's error would point at the wrong one.
  const allRowKeys = units.flatMap((_, i) => [`units.${i}.type`, `units.${i}.count`])

  return (
    <fieldset className="flex flex-col gap-3">
      <legend className="mb-1.5 text-label">Units</legend>
      <p className="-mt-1.5 text-body-sm text-ink-muted">Add a row for each kind: flats, shops, offices.</p>
      <datalist id={listId}>
        {commonUnits.map((unit) => (
          <option key={unit} value={unit} />
        ))}
      </datalist>

      <ul className="flex flex-col gap-3">
        {units.map((unit, i) => (
          <li key={unit.id} className="grid grid-cols-[minmax(0,1fr)_88px_44px] items-start gap-2 sm:grid-cols-[minmax(0,1fr)_120px_44px] sm:gap-3">
            <Field
              label="Kind of unit"
              list={listId}
              maxLength={100}
              value={unit.type}
              onChange={(e) => change(i, 'type', e.target.value)}
              placeholder="2-bed flat"
              errors={errors[`units.${i}.type`]}
            />
            <Field
              label="How many"
              inputMode="numeric"
              value={grouped(unit.count)}
              onChange={(e) => change(i, 'count', digits(e.target.value, 5))}
              placeholder="8"
              errors={errors[`units.${i}.count`]}
              className="rv-figure"
            />
            {units.length > 1 && (
              <button
                type="button"
                onClick={() =>
                  set(
                    { units: units.filter((_, j) => j !== i), owner_units: ownerUnits.filter((row) => row.unit !== unit.id) },
                    'units',
                    ...allRowKeys,
                    ...ownerUnitKeys(ownerUnits),
                  )
                }
                aria-label={`Remove ${unit.type.trim() || `row ${i + 1}`}`}
                className="mt-6.5 flex size-11 items-center justify-center rounded-sm text-ink-muted hover:bg-danger-soft hover:text-danger md:h-10"
              >
                <Trash2 size={20} strokeWidth={1.5} aria-hidden="true" />
              </button>
            )}
          </li>
        ))}
      </ul>
      {errors.units && (
        <p role="alert" className="text-body-sm text-danger">
          {errors.units[0]}
        </p>
      )}

      {units.length < maxUnitGroups && (
        <button
          type="button"
          onClick={() => set({ units: [...units, { id: Math.max(...units.map((unit) => unit.id)) + 1, type: '', count: '' }] }, 'units')}
          className="rv-btn w-fit"
        >
          <Plus size={20} strokeWidth={1.5} aria-hidden="true" />
          Add another kind
        </button>
      )}
    </fieldset>
  )
}

function Section({ title, intro, children }: { title: string; intro: string; children: ReactNode }) {
  return (
    <section className="rounded-md border border-line bg-surface">
      <header className="flex flex-col gap-1 border-b border-line p-4 md:p-6">
        <h3 className="text-h4">{title}</h3>
        <p className="text-body-sm text-ink-muted">{intro}</p>
      </header>
      <div className="flex flex-col gap-6 p-4 md:p-6">{children}</div>
    </section>
  )
}
