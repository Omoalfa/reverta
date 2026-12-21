import { useState, type FormEvent } from 'react'

import { fieldErrors } from '../../api/client'
import type { PaymentMethod, RentCycle, RentPeriod, Tenancy, Unit } from '../../api/types'
import { Field, Select, TextArea } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { Modal } from '../../components/Modal'
import { digits, formatDay, formatNaira, grouped } from '../../lib/format'
import { today } from '../deals/draft'
import { useAddTenant, useRecordRent, useSetTenancyEnd } from './api'
import { formatPeriod, methods, rentCycles } from './unit'

type Errors = Record<string, string[] | undefined>

function Buttons({ busy, busyLabel, label, onCancel }: { busy: boolean; busyLabel: string; label: string; onCancel: () => void }) {
  return (
    <div className="flex flex-col gap-3 sm:flex-row-reverse">
      <button type="submit" disabled={busy} className="rv-btn rv-btn-primary h-11 justify-center">
        {busy ? busyLabel : label}
      </button>
      <button type="button" onClick={onCancel} className="rv-btn h-11 justify-center">
        Cancel
      </button>
    </div>
  )
}

const emptyTenant = (unit: Unit) => ({
  name: '',
  phone: '',
  email: '',
  rent: unit.rent_kobo === null ? '' : String(Math.round(unit.rent_kobo / 100)),
  cycle: unit.rent_cycle,
  start: today(),
  end: '',
})

// Lets the unit to a tenant. What was typed stays if the dialog is closed, until the tenant is added.
export function AddTenantDialog({ unit, open, onClose }: { unit: Unit; open: boolean; onClose: () => void }) {
  const [draft, setDraft] = useState(() => emptyTenant(unit))
  const [checked, setChecked] = useState<Errors>({})
  const add = useAddTenant(unit.id)
  const errors: Errors = { ...fieldErrors(add.error), ...checked }
  const daily = draft.cycle === 'day'

  function set(change: Partial<typeof draft>) {
    setDraft((d) => ({ ...d, ...change }))
    setChecked({})
    if (add.error) add.reset()
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    const found: Errors = {}
    if (!draft.name.trim()) found.tenant_name = ['Enter the tenant’s name.']
    if (!/^\+?[0-9]{10,15}$/.test(draft.phone.replace(/\s/g, ''))) found.tenant_phone = ['Enter a phone number, such as 08031234567.']
    if (!Number(draft.rent)) found.rent_kobo = ['Enter the rent you agreed.']
    if (!draft.start) found.start_date = ['Choose the day they move in.']
    if (daily && !draft.end) found.end_date = ['Choose the check-out day.']
    if (draft.end && draft.end <= draft.start) found.end_date = ['Choose a day after they move in.']
    if (Object.keys(found).length) return setChecked(found)

    add.mutate(
      {
        tenant_name: draft.name,
        tenant_phone: draft.phone.replace(/\s/g, ''),
        tenant_email: draft.email.trim(),
        rent_kobo: Number(draft.rent) * 100,
        rent_cycle: draft.cycle,
        start_date: draft.start,
        end_date: draft.end || null,
      },
      {
        onSuccess: () => {
          setDraft(emptyTenant(unit))
          onClose()
        },
      },
    )
  }

  return (
    <Modal title={`Add a tenant to ${unit.label}`} open={open} onClose={onClose}>
      <form onSubmit={onSubmit} noValidate className="flex flex-col gap-4">
        <Field label="Tenant’s name" autoComplete="off" value={draft.name} maxLength={255} onChange={(e) => set({ name: e.target.value })} errors={errors.tenant_name} />
        <Field label="Phone" type="tel" inputMode="tel" value={draft.phone} onChange={(e) => set({ phone: e.target.value })} placeholder="08031234567" errors={errors.tenant_phone} />
        <Field label="Email" optional type="email" value={draft.email} onChange={(e) => set({ email: e.target.value })} errors={errors.tenant_email} />
        <div className="grid gap-4 sm:grid-cols-2">
          <Field
            label="Rent agreed"
            prefix="₦"
            inputMode="numeric"
            className="rv-figure"
            value={grouped(draft.rent)}
            onChange={(e) => set({ rent: digits(e.target.value, 11) })}
            errors={errors.rent_kobo}
          />
          <Select label="How often" value={draft.cycle} options={rentCycles} onChange={(e) => set({ cycle: e.target.value as RentCycle })} errors={errors.rent_cycle} />
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label={daily ? 'Check-in' : 'Moves in'} type="date" value={draft.start} onChange={(e) => set({ start: e.target.value })} errors={errors.start_date} />
          <Field
            label={daily ? 'Check-out' : 'Leaves'}
            optional={!daily}
            type="date"
            min={draft.start}
            value={draft.end}
            onChange={(e) => set({ end: e.target.value })}
            errors={errors.end_date}
          />
        </div>
        <p className="text-body-sm text-ink-muted">
          {daily
            ? 'A daily let is charged once, for every night of the stay.'
            : `Rent falls due on the day they move in, then every ${draft.cycle} after. Leave the last day empty if it isn’t agreed yet.`}
        </p>
        <FormError error={add.error} />
        <Buttons busy={add.isPending} busyLabel="Adding…" label="Add tenant" onCancel={onClose} />
      </form>
    </Modal>
  )
}

// Money collected for one period. It starts at what is still owed.
export function RecordPaymentDialog({ period, onClose }: { period: RentPeriod | null; onClose: () => void }) {
  return (
    <Modal title="Record a payment" open={period !== null} onClose={onClose}>
      {period && <PaymentForm key={period.id} period={period} onClose={onClose} />}
    </Modal>
  )
}

function PaymentForm({ period, onClose }: { period: RentPeriod; onClose: () => void }) {
  const owed = period.amount_due_kobo - period.amount_paid_kobo
  const [draft, setDraft] = useState({ amount: String(Math.round(owed / 100)), paidOn: today(), method: 'transfer' as PaymentMethod, note: '' })
  const [checked, setChecked] = useState<Errors>({})
  const record = useRecordRent(period.id)
  const errors: Errors = { ...fieldErrors(record.error), ...checked }

  function set(change: Partial<typeof draft>) {
    setDraft((d) => ({ ...d, ...change }))
    setChecked({})
    if (record.error) record.reset()
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    const amount = Number(draft.amount) * 100
    if (!amount) return setChecked({ amount_kobo: ['Enter how much was paid.'] })
    if (amount > owed) return setChecked({ amount_kobo: [`Only ${formatNaira(owed)} is still owed for this period.`] })
    if (!draft.paidOn || draft.paidOn > today()) return setChecked({ paid_on: ['Choose a day up to today.'] })

    record.mutate({ amount_kobo: amount, paid_on: draft.paidOn, method: draft.method, note: draft.note }, { onSuccess: onClose })
  }

  return (
    <form onSubmit={onSubmit} noValidate className="flex flex-col gap-4">
      <p className="text-body-sm text-ink-muted rv-figure">
        For {formatPeriod(period)}. {formatNaira(owed)} of {formatNaira(period.amount_due_kobo)} is still owed.
      </p>
      <Field
        label="Amount paid"
        prefix="₦"
        inputMode="numeric"
        className="rv-figure"
        value={grouped(draft.amount)}
        onChange={(e) => set({ amount: digits(e.target.value, 11) })}
        errors={errors.amount_kobo}
      />
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Paid on" type="date" max={today()} value={draft.paidOn} onChange={(e) => set({ paidOn: e.target.value })} errors={errors.paid_on} />
        <Select label="How" value={draft.method} options={methods} onChange={(e) => set({ method: e.target.value as PaymentMethod })} errors={errors.method} />
      </div>
      <TextArea label="Note" optional rows={3} maxLength={500} value={draft.note} onChange={(e) => set({ note: e.target.value })} placeholder="Paid to the site office." errors={errors.note} />
      <p className="text-body-sm text-ink-muted">You can take a payment off within a day of recording it, in case of a mistake. After that it stays.</p>
      <FormError error={record.error} />
      <Buttons busy={record.isPending} busyLabel="Recording…" label="Record payment" onCancel={onClose} />
    </form>
  )
}

// Moves the day the tenant leaves, or clears it while nothing is agreed.
export function EndDateDialog({ tenancy, onClose }: { tenancy: Tenancy | null; onClose: () => void }) {
  return (
    <Modal title={tenancy?.rent_cycle === 'day' ? 'Change the check-out day' : 'When does the tenant leave?'} open={tenancy !== null} onClose={onClose}>
      {tenancy && <EndForm key={tenancy.id} tenancy={tenancy} onClose={onClose} />}
    </Modal>
  )
}

function EndForm({ tenancy, onClose }: { tenancy: Tenancy; onClose: () => void }) {
  const daily = tenancy.rent_cycle === 'day'
  const [end, setEnd] = useState(tenancy.end_date ?? '')
  const [open, setOpen] = useState(!tenancy.end_date && !daily)
  const [checked, setChecked] = useState<string | null>(null)
  const save = useSetTenancyEnd(tenancy.id)
  const sent = fieldErrors(save.error).end_date

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    if (!open && !end) return setChecked('Choose the day they leave.')
    if (!open && end <= tenancy.start_date) return setChecked(`Choose a day after ${formatDay(tenancy.start_date)}.`)
    save.mutate(open ? null : end, { onSuccess: onClose })
  }

  return (
    <form onSubmit={onSubmit} noValidate className="flex flex-col gap-4">
      {!daily && (
        <label className="flex min-h-11 cursor-pointer items-center gap-3 text-body-sm">
          <input
            type="checkbox"
            checked={open}
            onChange={(e) => {
              setOpen(e.target.checked)
              setChecked(null)
              save.reset()
            }}
            className="size-5 accent-(--primary)"
          />
          No end agreed yet: rent keeps falling due every {tenancy.rent_cycle}
        </label>
      )}
      {!open && (
        <Field
          label={daily ? 'Check-out' : 'Leaves on'}
          type="date"
          min={tenancy.start_date}
          value={end}
          onChange={(e) => {
            setEnd(e.target.value)
            setChecked(null)
            save.reset()
          }}
          hint="If that falls partway through a period, the period costs their share of the rent."
          errors={checked ? [checked] : sent}
        />
      )}
      <FormError error={save.error} />
      <Buttons busy={save.isPending} busyLabel="Saving…" label="Save" onCancel={onClose} />
    </form>
  )
}
