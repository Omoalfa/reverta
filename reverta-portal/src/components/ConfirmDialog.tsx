import type { ReactNode } from 'react'

import { FormError } from './FormError'
import { Modal } from './Modal'

// Asks before something that can't be undone. Focus starts on the way out, so Enter alone does no harm.
export function ConfirmDialog({
  title,
  open,
  onClose,
  onConfirm,
  confirmLabel,
  cancelLabel,
  tone = 'danger',
  busy,
  error,
  children,
}: {
  title: string
  open: boolean
  onClose: () => void
  onConfirm: () => void
  confirmLabel: string
  cancelLabel: string
  tone?: 'danger' | 'primary'
  busy: boolean
  error: Error | null
  children: ReactNode
}) {
  return (
    <Modal title={title} open={open} onClose={onClose}>
      <p className="text-body-sm text-ink-muted">{children}</p>
      <FormError error={error} />
      <div className="flex flex-col gap-3 sm:flex-row sm:justify-end">
        <button type="button" onClick={onClose} className="rv-btn h-11 justify-center">
          {cancelLabel}
        </button>
        <button type="button" onClick={onConfirm} disabled={busy} className={`rv-btn h-11 justify-center ${tone === 'danger' ? 'rv-btn-danger' : 'rv-btn-primary'}`}>
          {confirmLabel}
        </button>
      </div>
    </Modal>
  )
}
