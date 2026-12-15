import { useId, type ReactNode } from 'react'

import { useDialog } from '../lib/useDialog'

// A small dialog in the middle of the screen, closed by Escape or a click outside it.
export function Modal({ title, open, onClose, children }: { title: string; open: boolean; onClose: () => void; children: ReactNode }) {
  const dialog = useDialog(open)
  const id = useId()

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
      className="m-auto w-[calc(100%-2rem)] max-w-md rounded-md bg-surface text-ink shadow-overlay backdrop:bg-black/50"
    >
      <div className="flex flex-col gap-4 p-5 md:p-6">
        <h2 id={id} className="text-h4">
          {title}
        </h2>
        {children}
      </div>
    </dialog>
  )
}
