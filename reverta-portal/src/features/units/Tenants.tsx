import { CalendarClock, ChevronDown, Mail, Phone, Plus, UserRound, Wallet } from 'lucide-react'
import { useState } from 'react'

import { firstError } from '../../api/client'
import type { RentPeriod, Tenancy, UnitDetail } from '../../api/types'
import { RemoveButton } from '../../components/RemoveButton'
import { formatDate, formatDay, formatNaira, plural } from '../../lib/format'
import { today } from '../deals/draft'
import { useRemoveReceipt } from './api'
import { AddTenantDialog, EndDateDialog, RecordPaymentDialog } from './TenantForms'
import { formatPeriod, formatRent, methodLabel } from './unit'

const status = {
  paid: ['Paid', 'rv-badge-success'],
  partial: ['Part paid', 'rv-badge-warning'],
  overdue: ['Overdue', 'rv-badge-danger'],
  upcoming: ['Not due yet', ''],
} as const

// Who rents the unit and how their rent stands. `manages` adds the buttons that change them.
export function TenantsCard({ unit, manages }: { unit: UnitDetail; manages: boolean }) {
  const [adding, setAdding] = useState(false)
  const [paying, setPaying] = useState<RentPeriod | null>(null)
  const [ending, setEnding] = useState<Tenancy | null>(null)
  const now = today()
  const running = unit.tenancies.filter(({ end_date }) => !end_date || end_date > now).reverse()
  const past = unit.tenancies.filter(({ end_date }) => end_date && end_date <= now)
  // A unit can be let again from the day the last tenant leaves. One who runs on has to be given an end first.
  const free = unit.listed_at && running.every(({ end_date }) => end_date)

  return (
    <section aria-label="Tenants" className="flex min-w-0 flex-col gap-5 rounded-md border border-line bg-surface p-5 md:p-6">
      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
        <div className="flex flex-col gap-1">
          <h3 className="text-h4">Tenants</h3>
          <p className="text-body-sm text-ink-muted">
            {unit.listed_at
              ? `Rent counts as overdue ${plural(unit.grace_days, 'day')} after it falls due.`
              : 'The unit can be let once it’s listed, as soon as the owner’s units are settled.'}
          </p>
        </div>
        {manages && free && (
          <button type="button" onClick={() => setAdding(true)} className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10">
            <Plus size={20} strokeWidth={1.5} aria-hidden="true" />
            {running.length ? 'Add the next tenant' : 'Add a tenant'}
          </button>
        )}
      </div>

      {running.length === 0 && (
        <div className="flex items-center gap-3 rounded-sm border border-dashed border-line p-4 text-body-sm text-ink-muted">
          <UserRound size={20} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />
          {past.length ? 'Nobody rents this unit now.' : 'Nobody has rented this unit yet.'}
          {manages && unit.listed_at && ' Add a tenant when you let it.'}
        </div>
      )}
      {running.map((tenancy) => (
        <TenancyBlock key={tenancy.id} tenancy={tenancy} manages={manages} onPay={setPaying} onEnd={setEnding} />
      ))}

      {past.length > 0 && (
        <details className="group flex flex-col gap-4 border-t border-line pt-5">
          <summary className="flex min-h-11 cursor-pointer list-none items-center justify-between gap-3 text-label hover:text-primary md:min-h-0 [&::-webkit-details-marker]:hidden">
            Past tenants ({past.length})
            <ChevronDown size={20} strokeWidth={1.5} aria-hidden="true" className="transition-transform group-open:rotate-180" />
          </summary>
          <div className="flex flex-col gap-5 pt-4">
            {past.map((tenancy) => (
              <TenancyBlock key={tenancy.id} tenancy={tenancy} manages={manages} onPay={setPaying} onEnd={setEnding} />
            ))}
          </div>
        </details>
      )}

      {manages && (
        <>
          <AddTenantDialog unit={unit} open={adding} onClose={() => setAdding(false)} />
          <RecordPaymentDialog period={paying} onClose={() => setPaying(null)} />
          <EndDateDialog tenancy={ending} onClose={() => setEnding(null)} />
        </>
      )}
    </section>
  )
}

function TenancyBlock({ tenancy, manages, onPay, onEnd }: { tenancy: Tenancy; manages: boolean; onPay: (period: RentPeriod) => void; onEnd: (tenancy: Tenancy) => void }) {
  const now = today()
  const coming = tenancy.start_date > now
  const daily = tenancy.rent_cycle === 'day'
  const when = coming
    ? `${daily ? 'Checks in' : 'Moves in'} on ${formatDay(tenancy.start_date)}`
    : `${daily ? 'Checked in' : 'Since'} ${formatDay(tenancy.start_date)}`
  const until = tenancy.end_date ? `${daily ? 'checks out' : 'leaves'} on ${formatDay(tenancy.end_date)}` : 'no end agreed'

  return (
    <div className="flex flex-col gap-4 rounded-md border border-line bg-bg p-4 md:p-5">
      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
        <div className="flex min-w-0 flex-col gap-1">
          <p className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <span className="text-label wrap-anywhere">{tenancy.tenant_name}</span>
            {coming && <span className="rv-badge rv-badge-info">Next tenant</span>}
          </p>
          <p className="text-body-sm text-ink-muted rv-figure">
            {formatRent(tenancy)}. {when}, {until}.
          </p>
          <p className="flex flex-wrap gap-x-4 text-body-sm">
            <a href={`tel:${tenancy.tenant_phone}`} className="flex min-h-11 items-center gap-1.5 text-primary hover:underline md:min-h-0">
              <Phone size={16} strokeWidth={1.5} aria-hidden="true" />
              {tenancy.tenant_phone}
            </a>
            {tenancy.tenant_email && (
              <a href={`mailto:${tenancy.tenant_email}`} className="flex min-h-11 min-w-0 items-center gap-1.5 text-primary hover:underline md:min-h-0">
                <Mail size={16} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />
                <span className="truncate">{tenancy.tenant_email}</span>
              </a>
            )}
          </p>
        </div>
        {manages && (
          <button type="button" onClick={() => onEnd(tenancy)} className="rv-btn h-11 justify-center max-sm:w-full md:h-10">
            <CalendarClock size={20} strokeWidth={1.5} aria-hidden="true" />
            {daily ? 'Change check-out' : tenancy.end_date ? 'Change leaving date' : 'Set leaving date'}
          </button>
        )}
      </div>

      {tenancy.owing_kobo > 0 && (
        <p className={`rounded-sm p-3 text-body-sm rv-figure ${tenancy.overdue_kobo > 0 ? 'bg-danger-soft text-danger' : 'bg-warning-soft text-ink'}`}>
          {formatNaira(tenancy.owing_kobo)} owed
          {tenancy.overdue_kobo > 0 && (tenancy.overdue_kobo === tenancy.owing_kobo ? ', all of it overdue' : `, ${formatNaira(tenancy.overdue_kobo)} of it overdue`)}.
        </p>
      )}

      <ul aria-label={`Rent from ${tenancy.tenant_name}`} className="flex flex-col divide-y divide-line">
        {tenancy.periods.map((period) => (
          <Period key={period.id} period={period} manages={manages} onPay={onPay} />
        ))}
      </ul>
    </div>
  )
}

function Period({ period, manages, onPay }: { period: RentPeriod; manages: boolean; onPay: (period: RentPeriod) => void }) {
  const [text, tone] = status[period.status]
  const owed = period.amount_due_kobo - period.amount_paid_kobo
  const remove = useRemoveReceipt(period.id)
  // A payment recorded by mistake can come off for a day. The server checks again when asked.
  const [openedAt] = useState(() => Date.now())
  const undoable = (recordedAt: string) => openedAt - new Date(recordedAt).getTime() < 24 * 3600_000

  return (
    <li className="flex flex-col gap-3 py-4 first:pt-0 last:pb-0">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2">
        <div className="flex min-w-0 flex-col gap-1">
          <span className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <span className="text-label rv-figure">{formatPeriod(period)}</span>
            <span className={`rv-badge ${tone}`}>{text}</span>
          </span>
          <span className="text-body-sm text-ink-muted rv-figure">
            {period.amount_paid_kobo > 0 && period.status !== 'paid'
              ? `${formatNaira(period.amount_paid_kobo)} of ${formatNaira(period.amount_due_kobo)} paid`
              : period.status === 'paid'
                ? `${formatNaira(period.amount_due_kobo)} paid`
                : `${formatNaira(period.amount_due_kobo)} due on ${formatDay(period.period_start)}`}
          </span>
        </div>
        {manages && owed > 0 && (
          <button type="button" onClick={() => onPay(period)} className="rv-btn h-11 justify-center max-sm:w-full md:h-10">
            <Wallet size={20} strokeWidth={1.5} aria-hidden="true" />
            Record payment
          </button>
        )}
      </div>

      {period.receipts.length > 0 && (
        <ul aria-label="Payments" className="flex flex-col gap-1 border-l-2 border-line pl-3">
          {period.receipts.map((receipt) => (
            <li key={receipt.id} className="flex min-h-11 items-center gap-2 text-body-sm md:min-h-0">
              <span className="min-w-0 flex-1 wrap-anywhere">
                <span className="text-ink rv-figure">{formatNaira(receipt.amount_kobo)}</span>
                <span className="text-ink-muted">
                  {' '}
                  by {methodLabel(receipt.method) === 'POS' ? 'POS' : methodLabel(receipt.method).toLowerCase()} on {formatDay(receipt.paid_on)}
                  {receipt.note && `: ${receipt.note}`}
                </span>
              </span>
              {manages && undoable(receipt.recorded_at) && (
                <RemoveButton
                  name={`the payment of ${formatNaira(receipt.amount_kobo)} recorded ${formatDate(receipt.recorded_at)}`}
                  busy={remove.isPending && remove.variables === receipt.id}
                  disabled={remove.isPending}
                  onClick={() => remove.mutate(receipt.id)}
                />
              )}
            </li>
          ))}
        </ul>
      )}
      {remove.error && (
        <p role="alert" className="text-body-sm text-danger">
          {firstError(remove.error)}
        </p>
      )}
    </li>
  )
}
