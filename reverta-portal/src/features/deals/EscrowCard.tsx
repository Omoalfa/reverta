import { ArrowRight, Lock } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'

import type { Deal } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { formatDate, formatNaira, plural } from '../../lib/format'
import type { Viewer } from '../proposals/proposal'
import { isPast, type Stage } from './agreement'
import { usePayUpfront } from './api'

// Where the upfront payment is: still to pay, held by Reverta, released to the owner, or given back. Nothing shows before both sides agree, or on
// a deal without one.
export function EscrowCard({ deal, stage, viewer, other }: { deal: Deal; stage: Stage; viewer: Viewer; other: string }) {
  const { escrow, proposal } = deal
  const amount = proposal.upfront_payment_kobo
  const developer = viewer === 'developer'

  if (escrow?.status === 'refunded') {
    return (
      <Card title="Upfront payment returned" amount={amount}>
        {developer ? (
          <>
            The talks ended, so the money is back in{' '}
            <Link to="/wallet" className="text-primary underline underline-offset-2">
              your wallet
            </Link>
            .
          </>
        ) : (
          `The talks ended, so the money went back to ${other}.`
        )}
      </Card>
    )
  }

  if (escrow?.status === 'released') {
    return (
      <Card title="Upfront payment released" amount={amount} badge={<span className="rv-badge rv-badge-success">Paid</span>}>
        {developer ? (
          `You both confirmed the signing, so the money went to ${other}.`
        ) : (
          <>
            You both confirmed the signing, so the money is in{' '}
            <Link to="/wallet" className="text-primary underline underline-offset-2">
              your wallet
            </Link>
            .
          </>
        )}
      </Card>
    )
  }

  if (escrow?.status === 'held' && escrow.held_until) {
    if (escrow.disputed_at) {
      return (
        <Card title="Upfront payment frozen" amount={amount} badge={<span className="rv-badge rv-badge-danger">Disputed</span>}>
          The payment is disputed with the bank. Reverta is looking into it, and the money can’t move until then.
          {!developer && ' Don’t sign or hand over the property yet.'}
        </Card>
      )
    }

    // The deadline was for the owner, who has met it.
    if (deal.agreement.owner_signed_at) {
      return (
        <Card title="Held by Reverta" amount={amount}>
          {developer ? `${other} gets it when you confirm the signing below.` : `It goes to your wallet when ${other} confirms the signing.`}
        </Card>
      )
    }

    const by = formatDate(escrow.held_until)
    const overdue = isPast(escrow.held_until)
    return (
      <Card
        title="Held by Reverta"
        amount={amount}
        badge={
          <span className={`rv-badge ${overdue ? 'rv-badge-warning' : ''}`}>
            {overdue ? `Was due ${by}` : developer ? `Owner signs by ${by}` : `Sign by ${by}`}
          </span>
        }
      >
        {developer
          ? overdue
            ? `${other} hasn’t signed in time. You can keep waiting, or end the talks and get the money back in your wallet.`
            : `${other} gets it once you’ve both confirmed the signing. If they haven’t signed by ${by}, you can end the talks and get it back.`
          : overdue
            ? `You can still sign, but ${other} can now end the talks and take the money back.`
            : `${other} has paid in full. The money is yours once you’ve both confirmed the signing. After ${by}, they can take it back if you haven’t signed.`}
      </Card>
    )
  }

  if (stage !== 'settled' || amount === 0) return null

  return (
    <Card title="Upfront payment" amount={amount} badge={<span className="rv-badge rv-badge-warning">Not paid yet</span>} action={developer && <Pay deal={deal} other={other} />}>
      {developer
        ? `Pay it to Reverta, not to ${other}. We hold it until you’ve both confirmed the signing.`
        : `${other} pays this to Reverta, and we’ll notify you when it arrives. Don’t sign or hand over the property before then.`}
    </Card>
  )
}

function Card({ title, amount, badge, action, children }: { title: string; amount: number; badge?: ReactNode; action?: ReactNode; children: ReactNode }) {
  return (
    <section aria-label="Escrow" className="flex flex-wrap items-center justify-between gap-x-8 gap-y-4 rounded-md border border-line bg-escrow-soft p-5 md:px-6">
      <div className="flex min-w-0 flex-1 basis-72 flex-col gap-1">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
          <h3 className="flex items-center gap-2 text-label">
            <span aria-hidden="true" className="size-2.5 rounded-pill bg-escrow" />
            {title}
          </h3>
          {badge}
        </div>
        <p className="text-figure-lg wrap-anywhere">{formatNaira(amount)}</p>
        <p className="max-w-prose text-body-sm text-ink-muted wrap-anywhere">{children}</p>
      </div>
      {action}
    </section>
  )
}

function Pay({ deal, other }: { deal: Deal; other: string }) {
  const [asking, setAsking] = useState(false)
  const pay = usePayUpfront(deal.id)
  // Still busy after a success: the browser is on its way to the payment page.
  const busy = pay.isPending || pay.isSuccess

  return (
    <>
      <button
        type="button"
        onClick={() => {
          pay.reset()
          setAsking(true)
        }}
        className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full"
      >
        <Lock size={20} strokeWidth={1.5} aria-hidden="true" />
        {deal.escrow ? 'Continue to payment' : 'Pay into escrow'}
      </button>
      <ConfirmDialog
        title={`Pay ${formatNaira(deal.proposal.upfront_payment_kobo)} into escrow?`}
        open={asking}
        onClose={() => setAsking(false)}
        onConfirm={() => pay.mutate()}
        confirmLabel={busy ? 'Opening the payment page…' : 'Go to payment'}
        cancelLabel="Not yet"
        tone="primary"
        busy={busy}
        error={pay.error}
      >
        <span className="block">
          {other} then has {plural(deal.escrow_days, 'day')} to sign. During that time you can’t end the talks or take the money back on your own.
        </span>
        <span className="mt-2 block">If {other} ends the talks, or doesn’t sign in time and you end them, the money goes to your Reverta wallet.</span>
      </ConfirmDialog>
    </>
  )
}

export function BackToAgreement({ id, label = 'Back to the agreement' }: { id: number; label?: string }) {
  return (
    <Link to={`/deals/${id}`} className="rv-btn rv-btn-primary h-11 justify-center">
      {label}
      <ArrowRight size={20} strokeWidth={1.5} aria-hidden="true" />
    </Link>
  )
}
