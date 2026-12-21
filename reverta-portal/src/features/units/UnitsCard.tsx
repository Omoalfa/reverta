import { Check, ChevronRight, DoorOpen, ListChecks, RotateCcw } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'

import type { Deal, Unit } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { FormError } from '../../components/FormError'
import { Modal } from '../../components/Modal'
import { Notice } from '../../components/Notice'
import { formatDate, formatNaira, plural } from '../../lib/format'
import { today } from '../deals/draft'
import { NoteDialog } from '../proposals/NoteDialog'
import type { Viewer } from '../proposals/proposal'
import { useAcceptOwnerUnits, useReturnOwnerUnits, useSaveFacilities } from './api'
import { FacilityList, FacilityPicker } from './Facilities'
import { byKind, formatRent } from './unit'

type Sides = { deal: Deal; viewer: Viewer; other: string }

// The finished building: its units, which of them are the owner's, and the facilities they share.
export function UnitsCard({ deal, viewer, other }: Sides) {
  const { units } = deal
  if (units.length === 0) return null

  const listed = units.filter(({ listed_at }) => listed_at).length
  const unpriced = units.filter(({ rent_kobo }) => rent_kobo === null).length
  const rented = units.filter(({ tenant }) => tenant && tenant.start_date <= today()).length

  return (
    <section aria-label="Units" className="flex flex-col gap-6 rounded-md border border-line bg-surface p-5 md:p-6">
      <div className="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
        <h3 className="text-h4">Units</h3>
        <p className="text-body-sm text-ink-muted rv-figure">
          {plural(units.length, 'unit')}, {listed ? 'listed for rent' : 'not listed yet'}
          {rented > 0 && `, ${rented} let`}
          {unpriced > 0 && `, ${unpriced} without a price`}
        </p>
      </div>

      <OwnersUnits deal={deal} viewer={viewer} other={other} />
      <BuildingFacilities deal={deal} viewer={viewer} />

      {byKind(units).map(([kind, group]) => (
        <div key={kind} className="flex flex-col gap-3">
          <h4 className="text-label wrap-anywhere">
            {kind} <span className="font-normal text-ink-muted rv-figure">({group.length})</span>
          </h4>
          <ul className="grid gap-3 lg:grid-cols-2">
            {group.map((unit) => (
              <li key={unit.id} className="min-w-0">
                <UnitRow unit={unit} deal={deal} viewer={viewer} other={other} />
              </li>
            ))}
          </ul>
        </div>
      ))}
    </section>
  )
}

function UnitRow({ unit, deal, viewer, other }: Sides & { unit: Unit }) {
  const cover = unit.photos[0]

  return (
    <Link
      to={`/deals/${deal.id}/units/${unit.id}`}
      className="flex items-center gap-3 rounded-sm border border-line bg-bg p-3 transition-colors hover:border-primary"
    >
      <span className="grid size-16 shrink-0 place-items-center overflow-hidden rounded-sm bg-primary-soft text-primary">
        {cover ? <img src={cover.url} alt="" loading="lazy" className="size-full object-cover" /> : <DoorOpen size={24} strokeWidth={1.5} aria-hidden="true" />}
      </span>
      <span className="flex min-w-0 flex-1 flex-col gap-1">
        <span className="text-label wrap-anywhere">{unit.label}</span>
        <span className={`text-body-sm rv-figure ${unit.rent_kobo === null ? 'text-warning' : 'text-ink-muted'}`}>{formatRent(unit)}</span>
        {unit.tenant && (
          <span className="text-body-sm text-ink-muted wrap-anywhere">
            {unit.tenant.start_date > today() ? 'Next tenant' : 'Let to'} {unit.tenant.tenant_name}
            {unit.tenant.overdue_kobo > 0 && <span className="text-danger rv-figure">, {formatNaira(unit.tenant.overdue_kobo)} overdue</span>}
          </span>
        )}
        {unit.for_owner && (
          <span className="rv-badge rv-badge-info w-fit max-w-full">
            {viewer === 'owner' ? 'Yours' : `${other}’s`}
            {!deal.owner_units_approved_at && ', not settled'}
          </span>
        )}
      </span>
      <ChevronRight size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-ink-muted" />
    </Link>
  )
}

// Which units go to the owner: the developer chooses, the owner answers, and then the whole building is listed.
function OwnersUnits({ deal, viewer, other }: Sides) {
  const { proposal, owner_units_submitted_at: submitted, owner_units_approved_at: approved, owner_units_return_note: note } = deal
  const [accepting, setAccepting] = useState(false)
  const [returning, setReturning] = useState<number | null>(null)
  const accept = useAcceptOwnerUnits(deal.id)
  const sendBack = useReturnOwnerUnits(deal.id)
  const owner = viewer === 'owner'
  if (proposal.owner_units.length === 0) return null

  const promised = proposal.owner_units.map(({ type, count }) => `${count} × ${type}`).join(', ')
  if (approved) {
    if (!deal.owner_units_auto_approved) return null
    return (
      <Notice tone="info">
        {owner ? 'Your' : `${other}’s`} time to answer about {owner ? 'your' : 'their'} units ran out, so they counted as accepted on {formatDate(approved)}.
      </Notice>
    )
  }

  if (!submitted) {
    return owner ? (
      <Notice tone="info">
        {note ? `You asked for different units: “${note}” ` : `You get ${promised}. `}
        You’ll get a notification when {other} {note ? 'chooses again' : 'chooses which ones are yours'}.
      </Notice>
    ) : (
      <div className="flex flex-col gap-4 rounded-md bg-primary-soft p-4 md:p-5">
        {note && (
          <p className="text-body-sm text-danger wrap-anywhere">
            {other} asked for different units: “{note}”
          </p>
        )}
        <p className="text-body-sm wrap-anywhere">
          {other} gets {promised}. Choose which ones. Every unit is listed for rent as soon as that is settled.
        </p>
        <Link to={`/deals/${deal.id}/owner-units`} className="rv-btn rv-btn-primary h-11 justify-center sm:w-fit md:h-10">
          <ListChecks size={20} strokeWidth={1.5} aria-hidden="true" />
          {note ? 'Choose again' : 'Choose their units'}
        </Link>
      </div>
    )
  }

  const by = formatDate(deal.owner_units_review_by!)
  if (!owner) {
    return (
      <Notice tone="info">
        {other} has your choice of their units. If they don’t answer by {by}, it counts as accepted. You can set up every unit meanwhile.
      </Notice>
    )
  }

  const yours = deal.units.filter(({ for_owner }) => for_owner)
  return (
    <div className="flex flex-col gap-4 rounded-md bg-primary-soft p-4 md:p-5">
      <p className="text-body-sm wrap-anywhere">
        {other} chose {yours.map(({ label }) => label).join(', ')} for you. Answer by {by}, or it counts as accepted.
      </p>
      <div className="flex flex-wrap gap-3">
        <button
          type="button"
          onClick={() => {
            accept.reset()
            setAccepting(true)
          }}
          className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10"
        >
          <Check size={20} strokeWidth={1.5} aria-hidden="true" />
          Accept
        </button>
        <button
          type="button"
          onClick={() => {
            sendBack.reset()
            setReturning(deal.id)
          }}
          className="rv-btn h-11 justify-center max-sm:w-full md:h-10"
        >
          <RotateCcw size={20} strokeWidth={1.5} aria-hidden="true" />
          Ask for others
        </button>
      </div>

      <ConfirmDialog
        title={`Accept ${plural(yours.length, 'unit')}?`}
        open={accepting}
        onClose={() => setAccepting(false)}
        onConfirm={() => accept.mutate(undefined, { onSuccess: () => setAccepting(false) })}
        confirmLabel={accept.isPending ? 'Accepting…' : 'Accept'}
        cancelLabel="Not yet"
        tone="primary"
        busy={accept.isPending}
        error={accept.error}
      >
        You can’t undo this. From then on you manage these units and collect their rent, and every unit in the building is listed for rent.
      </ConfirmDialog>
      <NoteDialog
        title="Ask for different units?"
        version={returning}
        onClose={() => setReturning(null)}
        answer={sendBack}
        label="Which ones would you rather have?"
        placeholder="I’d like the flats on the top floor."
        hint={`${other} will see this and choose again.`}
        required="Say what you’d rather have, so they know what to choose."
        submitLabel="Send"
      />
    </div>
  )
}

function BuildingFacilities({ deal, viewer }: { deal: Deal; viewer: Viewer }) {
  const shared = deal.property.unit_facilities
  const [draft, setDraft] = useState<string[] | null>(null)
  const save = useSaveFacilities(deal.id)
  const own = deal.units.filter(({ own_facilities }) => own_facilities).length
  if (viewer === 'owner' && shared.length === 0) return null

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2">
        <h4 className="text-label">Facilities every unit has</h4>
        {viewer === 'developer' && (
          <button
            type="button"
            onClick={() => {
              save.reset()
              setDraft(shared)
            }}
            className="rv-btn h-11 md:h-10"
          >
            {shared.length ? 'Edit' : 'Add facilities'}
          </button>
        )}
      </div>
      {shared.length > 0 ? (
        <FacilityList facilities={shared} />
      ) : (
        <p className="text-body-sm text-ink-muted">List them once here and every unit gets them. You can still change them on any unit.</p>
      )}
      {own > 0 && <p className="text-body-sm text-ink-muted">{plural(own, 'unit has its', 'units have their')} own list instead.</p>}

      <Modal title="Facilities every unit has" open={draft !== null} onClose={() => setDraft(null)}>
        {draft && <FacilityPicker value={draft} onChange={setDraft} />}
        <FormError error={save.error} />
        <div className="flex flex-col gap-3 sm:flex-row-reverse">
          <button
            type="button"
            disabled={save.isPending}
            onClick={() => draft && save.mutate(draft, { onSuccess: () => setDraft(null) })}
            className="rv-btn rv-btn-primary h-11 justify-center"
          >
            {save.isPending ? 'Saving…' : 'Save for every unit'}
          </button>
          <button type="button" onClick={() => setDraft(null)} className="rv-btn h-11 justify-center">
            Cancel
          </button>
        </div>
      </Modal>
    </div>
  )
}
