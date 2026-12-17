import { LoaderCircle, Trash2 } from 'lucide-react'

// Takes one file off a list.
export function RemoveButton({ name, busy, disabled, onClick }: { name: string; busy: boolean; disabled: boolean; onClick: () => void }) {
  const Icon = busy ? LoaderCircle : Trash2

  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      aria-label={`Remove ${name}`}
      className="flex size-11 shrink-0 items-center justify-center rounded-sm text-ink-muted hover:bg-danger-soft hover:text-danger disabled:opacity-50 md:size-10"
    >
      <Icon size={20} strokeWidth={1.5} aria-hidden="true" className={busy ? 'animate-spin' : ''} />
    </button>
  )
}
