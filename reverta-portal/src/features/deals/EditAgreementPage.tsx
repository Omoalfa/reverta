import { ArrowLeft, LoaderCircle, Plus, Send, Trash2 } from 'lucide-react'
import { useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Link, Navigate, useNavigate, useParams } from 'react-router'

import { fieldErrors } from '../../api/client'
import type { Deal, Party } from '../../api/types'
import { ChangeList } from '../../components/ChangeList'
import { Field, Select, TextArea } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { formatDay, plural } from '../../lib/format'
import type { Viewer } from '../proposals/proposal'
import { agreementChanges, leaseEnd, partyName } from './agreement'
import { useReviseAgreement } from './api'
import { check, dueDay, maxMilestones, maxResponsibilities, toDraft, toTerms, today, type AgreementDraft, type Errors } from './draft'
import { LoadedDeal } from './LoadedDeal'

export function EditAgreementPage() {
  return (
    <LoadedDeal id={Number(useParams().id)}>
      {(deal, viewer, other) =>
        // Nothing to change once talks are over or a signed copy is on file. The agreement's page says why.
        deal.status === 'agreement' && deal.documents.length === 0 ? (
          <EditAgreement deal={deal} viewer={viewer} other={other} />
        ) : (
          <Navigate to={`/deals/${deal.id}`} replace />
        )
      }
    </LoadedDeal>
  )
}

function EditAgreement({ deal, viewer, other }: { deal: Deal; viewer: Viewer; other: string }) {
  const navigate = useNavigate()
  const form = useRef<HTMLFormElement>(null)
  // The version the form started from. A background refresh mustn't swap it under someone's edits.
  const [{ agreement: editing, proposal, property }] = useState(deal)
  const [draft, setDraft] = useState(() => toDraft(editing))
  const [note, setNote] = useState('')
  const [checked, setChecked] = useState<Errors>({})
  const submit = useReviseAgreement(deal.id, editing.version)
  const errors: Errors = { ...fieldErrors(submit.error), ...checked }
  const changes = agreementChanges(editing, toTerms(draft), viewer, other)
  const page = `/deals/${deal.id}`

  // Rows come and go, so editing one list clears all of that list's errors with `${name}.`.
  function set(change: Partial<AgreementDraft>) {
    const names = Object.keys(change)
    setDraft((d) => ({ ...d, ...change }))
    setChecked(Object.fromEntries(Object.entries(errors).filter(([key]) => !names.includes(key.split('.')[0]))))
    if (submit.error) submit.reset()
  }

  function showFirstError() {
    requestAnimationFrame(() => {
      const field = form.current?.querySelector<HTMLElement>('[aria-invalid="true"], [role="alert"]')
      field?.focus({ preventScroll: true })
      field?.scrollIntoView({ block: 'center' })
    })
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    const problems = check(draft, proposal.construction_months)
    setChecked(problems)
    if (Object.keys(problems).length) return showFirstError()

    submit.mutate(
      { ...toTerms(draft), note: note.trim() },
      { onSuccess: () => navigate(page, { replace: true }), onError: showFirstError },
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={page} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          Back to the agreement
        </Link>
        <div className="flex flex-col gap-1">
          <h2 className="text-h3 wrap-anywhere">{property.title}</h2>
          <p className="text-body-sm text-ink-muted wrap-anywhere">Agreement with {other}</p>
        </div>
      </header>

      <form ref={form} onSubmit={onSubmit} noValidate className="grid items-start gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <div className="flex min-w-0 flex-col gap-6">
          <Section title="Commencement date" intro="The day the lease starts and the developer takes over the property.">
            <div className="sm:max-w-xs">
              <Field
                label="Lease starts on"
                type="date"
                min={addDay(today())}
                value={draft.commencement_date}
                onChange={(e) => set({ commencement_date: e.target.value })}
                hint={
                  draft.commencement_date
                    ? `The ${plural(proposal.lease_years, 'year')} end on ${formatDay(leaseEnd(draft.commencement_date, proposal.lease_years))}.`
                    : 'Leave time for the upfront payment and for everyone to sign.'
                }
                errors={errors.commencement_date}
                className="rv-figure"
              />
            </div>
            {property.site_condition === 'existing_building' && (
              <p className="text-body-sm text-ink-muted">
                If there are tenants, pick a day after every tenancy ends, with the notice period the law requires.
              </p>
            )}
          </Section>

          <Section
            title="Milestones"
            intro={`The stages the owner can follow. Construction takes ${plural(proposal.construction_months, 'month')}, so the last one falls then.`}
          >
            <MilestoneRows draft={draft} errors={errors} set={set} />
          </Section>

          <Section title="Who does what" intro="Name one side for each, or both.">
            <ResponsibilityRows rows={draft.responsibilities} viewer={viewer} other={other} errors={errors} set={set} />
          </Section>
        </div>

        <aside aria-label="Your version" className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5 md:sticky md:top-22">
          <h3 className="text-h4">Version {editing.version + 1}</h3>
          <ChangeList changes={changes} />
          <TextArea
            label={`Note to ${other}`}
            optional
            value={note}
            onChange={(e) => {
              setNote(e.target.value)
              if (submit.error) submit.reset()
            }}
            maxLength={1000}
            rows={3}
            placeholder="My last tenant leaves in February."
            errors={errors.note}
          />
          <FormError error={submit.error} />
          <div className="flex flex-col gap-2">
            <button type="submit" disabled={submit.isPending || changes.length === 0} className="rv-btn rv-btn-primary h-11 justify-center">
              {submit.isPending ? 'Sending…' : `Send version ${editing.version + 1}`}
              {submit.isPending ? (
                <LoaderCircle size={20} strokeWidth={1.5} aria-hidden="true" className="animate-spin" />
              ) : (
                <Send size={20} strokeWidth={1.5} aria-hidden="true" />
              )}
            </button>
            <p className="text-center text-body-sm text-ink-muted">Sending it means you agree to it. {other} then agrees or sends changes.</p>
          </div>
        </aside>
      </form>
    </div>
  )
}

type Set = (change: Partial<AgreementDraft>) => void

const nextId = (rows: { id: number }[]) => Math.max(-1, ...rows.map((row) => row.id)) + 1

function MilestoneRows({ draft: { milestones, commencement_date }, errors, set }: { draft: AgreementDraft; errors: Errors; set: Set }) {
  const last = milestones.length - 1
  const change = (id: number, field: 'name' | 'month', value: string) =>
    set({ milestones: milestones.map((row) => (row.id === id ? { ...row, [field]: value } : row)) })

  return (
    <div className="flex flex-col gap-4">
      <ul className="flex flex-col gap-4">
        {milestones.map(({ id, name, month }, i) => (
          <li key={id} className="grid grid-cols-[minmax(0,1fr)_100px_44px] items-start gap-2 sm:grid-cols-[minmax(0,1fr)_140px_44px] sm:gap-3">
            <TextLine
              label="Milestone"
              maxLength={100}
              value={name}
              onChange={(value) => change(id, 'name', value)}
              placeholder="Roofing"
              errors={errors[`milestones.${i}.name`]}
            />
            <Field
              label="Month"
              inputMode="numeric"
              value={month}
              readOnly={i === last}
              onChange={(e) => change(id, 'month', e.target.value.replace(/\D/g, '').replace(/^0+/, '').slice(0, 3))}
              hint={dueDay(commencement_date, month)}
              errors={errors[`milestones.${i}.month`]}
              className={`rv-figure ${i === last ? 'bg-transparent! text-ink-muted' : ''}`}
            />
            {i !== last && <RemoveButton name={name || `milestone ${i + 1}`} onClick={() => set({ milestones: milestones.filter((row) => row.id !== id) })} />}
          </li>
        ))}
      </ul>
      <ListError message={errors.milestones?.[0]} />
      {milestones.length < maxMilestones && (
        <AddButton
          // Before the last one, which stays where construction ends.
          onClick={() => set({ milestones: [...milestones.slice(0, last), { id: nextId(milestones), name: '', month: '' }, milestones[last]] })}
        >
          Add a milestone
        </AddButton>
      )}
    </div>
  )
}

function ResponsibilityRows({
  rows,
  viewer,
  other,
  errors,
  set,
}: {
  rows: AgreementDraft['responsibilities']
  viewer: Viewer
  other: string
  errors: Errors
  set: Set
}) {
  const parties = (['owner', 'developer', 'both'] as const).map((party) => ({ value: party, label: partyName(party, viewer, other) }))
  const change = (id: number, edit: { task: string } | { party: Party }) =>
    set({ responsibilities: rows.map((row) => (row.id === id ? { ...row, ...edit } : row)) })

  return (
    <div className="flex flex-col gap-4">
      <ul className="flex flex-col gap-4">
        {rows.map(({ id, task, party }, i) => (
          <li
            key={id}
            className="grid grid-cols-[minmax(0,1fr)_44px] items-start gap-2 not-last:max-sm:border-b not-last:max-sm:border-line not-last:max-sm:pb-4 sm:grid-cols-[minmax(0,1fr)_180px_44px] sm:gap-3"
          >
            <div className="max-sm:col-span-2">
              <TextLine
                label="What has to be done"
                maxLength={255}
                value={task}
                onChange={(value) => change(id, { task: value })}
                placeholder="Security on site"
                errors={errors[`responsibilities.${i}.task`]}
              />
            </div>
            <Select
              label="Who"
              placeholder="Choose"
              options={parties}
              value={party}
              onChange={(e) => change(id, { party: e.target.value as Party })}
              errors={errors[`responsibilities.${i}.party`]}
            />
            {rows.length > 1 && (
              <RemoveButton name={task || `responsibility ${i + 1}`} onClick={() => set({ responsibilities: rows.filter((row) => row.id !== id) })} />
            )}
          </li>
        ))}
      </ul>
      <ListError message={errors.responsibilities?.[0]} />
      {rows.length < maxResponsibilities && (
        <AddButton onClick={() => set({ responsibilities: [...rows, { id: nextId(rows), task: '', party: '' }] })}>Add a responsibility</AddButton>
      )}
    </div>
  )
}

// One line of text that wraps and grows, so the wording they agree to is never cut off.
function TextLine({
  onChange,
  ...props
}: {
  label: string
  value: string
  onChange: (value: string) => void
  maxLength: number
  placeholder: string
  errors?: string[]
}) {
  return (
    <TextArea
      {...props}
      rows={1}
      onChange={(e) => onChange(e.target.value.replace(/\n/g, ' '))}
      className="field-sizing-content min-h-11! resize-none! md:min-h-10! md:py-1.75!"
    />
  )
}

function RemoveButton({ name, onClick }: { name: string; onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-label={`Remove ${name}`}
      className="mt-6.5 flex size-11 items-center justify-center rounded-sm text-ink-muted hover:bg-danger-soft hover:text-danger md:h-10"
    >
      <Trash2 size={20} strokeWidth={1.5} aria-hidden="true" />
    </button>
  )
}

function AddButton({ onClick, children }: { onClick: () => void; children: ReactNode }) {
  return (
    <button type="button" onClick={onClick} className="rv-btn h-11 w-fit md:h-10">
      <Plus size={20} strokeWidth={1.5} aria-hidden="true" />
      {children}
    </button>
  )
}

function ListError({ message }: { message?: string }) {
  return message ? (
    <p role="alert" className="text-body-sm text-danger">
      {message}
    </p>
  ) : null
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

function addDay(day: string) {
  const next = new Date(`${day}T00:00Z`)
  next.setUTCDate(next.getUTCDate() + 1)
  return next.toISOString().slice(0, 10)
}
