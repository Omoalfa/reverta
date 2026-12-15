import { ArrowLeft, Building, Home, LoaderCircle, Plus, Send, Trash2 } from 'lucide-react'
import { useId, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Link, Navigate, useLocation, useNavigate } from 'react-router'

import { fieldErrors } from '../../api/client'
import type { Property, ProposalTerms } from '../../api/types'
import { ChoiceCards, Field, TextArea, type Choice } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { Skeleton } from '../../components/Skeleton'
import { formatNumber, label } from '../../lib/format'
import { OpenListing } from '../properties/browse/OpenListing'
import { Location } from '../properties/PropertySummary'
import { useSubmitProposal } from './api'
import { check, emptyDraft, maxUnitGroups, toTerms, type Draft, type Errors } from './draft'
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

export function ProposePage() {
  return <OpenListing skeleton={<ProposeSkeleton />}>{(property) => <Propose property={property} />}</OpenListing>
}

function Propose({ property }: { property: Property }) {
  const { state } = useLocation()
  const listing = `/dev/properties/${property.id}`
  // One proposal at a time. The listing shows the one that's waiting, which is also where submitting leads.
  if (property.my_proposal) return <Navigate to={listing} replace state={state} />

  return <ProposalForm property={property} listing={listing} />
}

function ProposalForm({ property, listing }: { property: Property; listing: string }) {
  const { state } = useLocation()
  const navigate = useNavigate()
  const submit = useSubmitProposal(property.id)
  const form = useRef<HTMLFormElement>(null)
  const [today] = useState(() => new Date())

  const [draft, setDraft] = useState<Draft>(emptyDraft)
  const [checked, setChecked] = useState<Errors>({})
  const errors: Errors = { ...fieldErrors(submit.error), ...checked }
  const terms = toTerms(draft)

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
      onSuccess: () => navigate(listing, { replace: true, state }),
      onError: showFirstError,
    })
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={listing} state={state} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          Back to the property
        </Link>
        <div className="flex flex-col gap-1">
          <h2 className="text-h3 wrap-anywhere">{property.title}</h2>
          <Location property={property} />
        </div>
      </header>

      <form ref={form} onSubmit={onSubmit} noValidate className="grid items-start gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <div className="flex min-w-0 flex-col gap-6">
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
            <UnitRows units={draft.units} errors={errors} set={set} />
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

          <Section title="Time" intro="The lease starts when construction finishes. When it ends, the property goes back to the owner.">
            <div className="grid gap-6 sm:grid-cols-2">
              <Field
                label="Construction time"
                inputMode="numeric"
                suffix="months"
                value={draft.construction_months}
                onChange={(e) => set({ construction_months: digits(e.target.value, 3) }, 'construction_months')}
                placeholder="18"
                errors={errors.construction_months}
                className="rv-figure"
              />
              <Field
                label="Lease length"
                inputMode="numeric"
                suffix="years"
                value={draft.lease_years}
                onChange={(e) => set({ lease_years: digits(e.target.value, 2) }, 'lease_years')}
                placeholder="25"
                errors={errors.lease_years}
                className="rv-figure"
              />
            </div>
          </Section>

          <Section title="Money" intro="You pay for construction yourself. This is what the owner receives on top.">
            <div className="grid gap-6 sm:grid-cols-2">
              <Field
                label="Upfront payment"
                inputMode="numeric"
                prefix="₦"
                value={grouped(draft.upfront_naira)}
                onChange={(e) => set({ upfront_naira: digits(e.target.value, 12) }, 'upfront_payment_kobo')}
                placeholder="20,000,000"
                hint="Paid into escrow, and released when you both confirm."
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
                hint="Of the rent collected during the lease."
                errors={errors.owner_share_bps}
                className="rv-figure"
              />
            </div>
          </Section>
        </div>

        <aside aria-label="Your proposal so far" className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5 md:sticky md:top-22">
          <h3 className="text-h4">Your proposal</h3>
          <TermsList terms={terms} from={today} />
          <FormError error={submit.error} />
          <div className="flex flex-col gap-2">
            <button type="submit" disabled={submit.isPending} className="rv-btn rv-btn-primary h-11 justify-center">
              {submit.isPending ? 'Sending…' : 'Submit proposal'}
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

function UnitRows({
  units,
  errors,
  set,
}: {
  units: Draft['units']
  errors: Errors
  set: (change: Partial<Draft>, ...keys: string[]) => void
}) {
  const listId = useId()
  const change = (i: number, field: 'type' | 'count', value: string) =>
    set({ units: units.map((unit, j) => (j === i ? { ...unit, [field]: value } : unit)) }, 'units', `units.${i}.${field}`)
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
                onClick={() => set({ units: units.filter((_, j) => j !== i) }, 'units', ...allRowKeys)}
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

function ProposeSkeleton() {
  return (
    <div role="status" aria-label="Loading the property" className="flex flex-col gap-6">
      <Skeleton className="h-5 w-36" />
      <Skeleton className="h-8 w-1/2" />
      <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <Skeleton className="h-96 rounded-md" />
        <Skeleton className="h-80 rounded-md" />
      </div>
    </div>
  )
}
