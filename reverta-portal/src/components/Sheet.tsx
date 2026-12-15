import { X } from 'lucide-react'
import { useEffect, useId, useRef, type ReactNode } from 'react'

// A panel that slides over the bottom of a small screen. The native dialog traps focus and closes on Escape.
export function Sheet({
  title,
  open,
  onClose,
  footer,
  children,
}: {
  title: string
  open: boolean
  onClose: () => void
  footer?: ReactNode
  children: ReactNode
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  const id = useId()

  useEffect(() => {
    const element = dialog.current
    if (!open || !element) return

    element.showModal()
    document.body.style.overflow = 'hidden'
    return () => {
      element.close()
      document.body.style.overflow = ''
    }
  }, [open])

  return (
    <dialog
      ref={dialog}
      aria-labelledby={id}
      onCancel={(event) => {
        event.preventDefault()
        onClose()
      }}
      // Only a click on the backdrop lands on the dialog itself; the panel fills the rest.
      onClick={(event) => event.target === event.currentTarget && onClose()}
      className="fixed top-auto bottom-0 m-0 max-h-[85svh] w-full max-w-none overflow-hidden rounded-t-md bg-surface text-ink shadow-overlay backdrop:bg-black/50 open:flex"
    >
      <div className="flex min-h-0 w-full flex-col">
        <header className="flex items-center justify-between border-b border-line py-2 pr-2 pl-4">
          <h2 id={id} className="text-h4">
            {title}
          </h2>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="flex size-11 items-center justify-center rounded-sm text-ink-muted hover:text-ink"
          >
            <X size={24} strokeWidth={1.5} aria-hidden="true" />
          </button>
        </header>
        <div className="min-h-0 flex-1 overflow-y-auto p-4">{children}</div>
        {footer && (
          <footer className="border-t border-line p-4 pb-[calc(1rem+env(safe-area-inset-bottom))]">{footer}</footer>
        )}
      </div>
    </dialog>
  )
}
