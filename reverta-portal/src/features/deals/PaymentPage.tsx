import { CircleCheck, CircleX, Clock, LoaderCircle, WifiOff, type LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { useParams } from 'react-router'

import { ApiError } from '../../api/client'
import { formatNaira } from '../../lib/format'
import { usePaymentCheck } from './api'
import { BackToAgreement } from './EscrowCard'

// Where the payment provider sends the developer back to. It keeps asking for a while, since a bank transfer can take a few
// minutes to show.
export function PaymentPage() {
  const id = Number(useParams().id)
  const { data: payment, error, isFetching, refetch, waiting } = usePaymentCheck(id)

  if (payment?.status === 'paid') {
    return (
      <Result icon={CircleCheck} tone="bg-success-soft text-success" title={`${formatNaira(payment.amount_kobo)} is in escrow`} action={<BackToAgreement id={id} />}>
        Your payment arrived and Reverta is holding it. The owner has been told they can sign the agreement.
      </Result>
    )
  }
  if (payment?.status === 'failed' || payment?.status === 'reversed') {
    return (
      <Result icon={CircleX} tone="bg-danger-soft text-danger" title="The payment didn’t go through" action={<BackToAgreement id={id} label="Go back and try again" />}>
        Nothing is in escrow. If your bank shows a charge, it should reverse it. You can try again from the agreement.
      </Result>
    )
  }
  if (error) {
    const gone = error instanceof ApiError && error.status < 500
    return (
      <Result
        icon={gone ? CircleX : WifiOff}
        tone="bg-warning-soft text-warning"
        title={gone ? 'We couldn’t find this payment' : 'We couldn’t check your payment'}
        action={gone ? <BackToAgreement id={id} /> : <CheckAgain busy={isFetching} onClick={() => refetch()} />}
      >
        {gone ? 'Open the agreement to see where the deal stands.' : 'If you’ve paid, don’t pay again. The money is safe, and it will show on the agreement once we hear from the bank.'}
      </Result>
    )
  }
  if (payment && !waiting) {
    return (
      <Result
        icon={Clock}
        tone="bg-warning-soft text-warning"
        title="We haven’t received it yet"
        action={
          <div className="flex flex-wrap justify-center gap-3">
            <CheckAgain busy={isFetching} onClick={() => refetch()} />
            <BackToAgreement id={id} />
          </div>
        }
      >
        If you’ve paid, don’t pay again: a bank transfer can take a few minutes. You can leave this page, and we’ll notify you when it arrives. If you didn’t finish, continue from the agreement.
      </Result>
    )
  }

  return (
    <Result icon={LoaderCircle} spin tone="bg-primary-soft text-primary" title="Checking your payment">
      This usually takes a few seconds.
    </Result>
  )
}

function CheckAgain({ busy, onClick }: { busy: boolean; onClick: () => void }) {
  return (
    <button type="button" onClick={onClick} disabled={busy} className="rv-btn h-11 justify-center">
      {busy ? 'Checking…' : 'Check again'}
    </button>
  )
}

function Result({ icon: Icon, tone, title, spin, action, children }: { icon: LucideIcon; tone: string; title: string; spin?: boolean; action?: ReactNode; children: ReactNode }) {
  return (
    <section role="status" className="mx-auto flex w-full max-w-lg flex-col items-center gap-4 rounded-md border border-line bg-surface px-6 py-12 text-center md:mt-8">
      <span className={`grid size-14 place-items-center rounded-pill ${tone}`}>
        <Icon size={28} strokeWidth={1.5} aria-hidden="true" className={spin ? 'motion-safe:animate-spin' : ''} />
      </span>
      <h2 className="text-h3 wrap-anywhere">{title}</h2>
      <p className="text-body-sm text-ink-muted">{children}</p>
      {action && <div className="pt-2">{action}</div>}
    </section>
  )
}
