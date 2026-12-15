import { useEffect, useRef } from 'react'

// Drives a native <dialog>, which traps focus, closes on Escape and gives focus back to what opened it.
// The page behind stops scrolling while it's open.
export function useDialog(open: boolean) {
  const dialog = useRef<HTMLDialogElement>(null)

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

  return dialog
}
