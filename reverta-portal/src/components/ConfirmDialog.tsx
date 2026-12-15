import { useId, type ReactNode } from 'react'

import { useDialog } from '../lib/useDialog'
import { FormError } from './FormError'

// Asks before something that can't be undone. Focus starts on the way out, so Enter alone does no harm.
export function ConfirmDialog({
  title,
  open,
  onClose,
  onConfirm,
  confirmLabel,
  cancelLabel,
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
  busy: boolean
  error: Error | null
  children: ReactNode
}) {
  const dialog = useDialog(open)
  const id = useId()

  return (
    <dialog
      ref={dialog}
      aria-labelledby={id}
      aria-describedby={`${id}-text`}
      onCancel={(event) => {
        event.preventDefault()
        onClose()
      }}
      onClick={(event) => event.target === event.currentTarget && onClose()}
      className="m-auto w-[calc(100%-2rem)] max-w-md rounded-md bg-surface text-ink shadow-overlay backdrop:bg-black/50"
    >
      <div className="flex flex-col gap-4 p-5 md:p-6">
        <h2 id={id} className="text-h4">
          {title}
        </h2>
        <p id={`${id}-text`} className="text-body-sm text-ink-muted">
          {children}
        </p>
        <FormError error={error} />
        <div className="flex flex-col gap-3 sm:flex-row sm:justify-end">
          <button type="button" onClick={onClose} className="rv-btn h-11 justify-center">
            {cancelLabel}
          </button>
          <button type="button" onClick={onConfirm} disabled={busy} className="rv-btn rv-btn-danger h-11 justify-center">
            {confirmLabel}
          </button>
        </div>
      </div>
    </dialog>
  )
}
