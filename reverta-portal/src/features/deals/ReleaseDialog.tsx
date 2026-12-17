import { useState, type FormEvent } from 'react'

import type { Deal } from '../../api/types'
import { Field } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { Modal } from '../../components/Modal'
import { digits, formatDay, formatNaira, grouped } from '../../lib/format'
import { leaseEnd } from './agreement'
import { useConfirmDeveloperSigning } from './api'

// The developer's last step, which moves money and can't be undone, so it takes more than one click: they tick that they checked the copy
// and type the amount. It works from the deal as it was when the dialog opened.
export function ReleaseDialog({ deal, other, onClose }: { deal: Deal; other: string; onClose: () => void }) {
  const { agreement, proposal } = deal
  const kobo = proposal.upfront_payment_kobo
  const amount = formatNaira(kobo)
  const [checked, setChecked] = useState(false)
  const [typed, setTyped] = useState('')
  const [tried, setTried] = useState(false)
  const confirm = useConfirmDeveloperSigning(deal.id)
  const wrongAmount = kobo > 0 && Number(typed) * 100 !== kobo

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    setTried(true)
    if (!checked || wrongAmount) return
    confirm.mutate({ version: agreement.version, release_kobo: kobo > 0 ? Number(typed) * 100 : 0 }, { onSuccess: onClose })
  }

  return (
    <Modal title={kobo > 0 ? `Release ${amount} to ${other}?` : 'Make the deal binding?'} open onClose={onClose}>
      <form onSubmit={onSubmit} noValidate className="flex flex-col gap-5">
        <div className="flex flex-col gap-2 text-body-sm text-ink-muted">
          <p className="text-label text-ink">You can’t undo this. As soon as you confirm:</p>
          <ul className="flex list-disc flex-col gap-1 pl-5 wrap-anywhere">
            {kobo > 0 && (
              <li>
                {amount} leaves escrow and goes to {other}
              </li>
            )}
            <li>the agreement binds you both, and neither of you can end the talks</li>
            {agreement.commencement_date && (
              <li>
                the lease is set from {formatDay(agreement.commencement_date)} to {formatDay(leaseEnd(agreement.commencement_date, proposal.lease_years))}
              </li>
            )}
          </ul>
        </div>

        <div className="flex flex-col gap-1.5">
          <label className="flex items-start gap-3 text-body-sm">
            <input
              type="checkbox"
              autoFocus
              checked={checked}
              onChange={(event) => setChecked(event.target.checked)}
              aria-invalid={tried && !checked ? true : undefined}
              aria-describedby={tried && !checked ? 'unchecked' : undefined}
              className="mt-0.5 size-5 shrink-0 accent-primary"
            />
            I’ve opened the signed copy. Every page is there, and everyone has signed.
          </label>
          {tried && !checked && (
            <p id="unchecked" className="text-body-sm text-danger">
              Check the signed copy before you confirm.
            </p>
          )}
        </div>

        {kobo > 0 && (
          <Field
            label="Type the amount to release"
            prefix="₦"
            inputMode="numeric"
            autoComplete="off"
            value={grouped(typed)}
            onChange={(event) => {
              setTyped(digits(event.target.value, 12))
              if (confirm.error) confirm.reset()
            }}
            hint={`Type ${amount.slice(1)} to show you mean it.`}
            errors={tried && wrongAmount ? [`That isn’t the amount in escrow. Type ${amount.slice(1)}.`] : undefined}
          />
        )}

        <FormError error={confirm.error} />
        <div className="flex flex-col gap-3 sm:flex-row-reverse">
          <button type="submit" disabled={confirm.isPending} className="rv-btn rv-btn-primary h-11 justify-center">
            {confirm.isPending ? 'Confirming…' : kobo > 0 ? 'Confirm and release' : 'Confirm the signing'}
          </button>
          <button type="button" onClick={onClose} disabled={confirm.isPending} className="rv-btn h-11 justify-center">
            Not yet
          </button>
        </div>
      </form>
    </Modal>
  )
}
