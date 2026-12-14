import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'

// Every empty list says what happens next, per the PDD.
export function EmptyState({
  icon: Icon,
  title,
  children,
  action,
}: {
  icon: LucideIcon
  title: string
  children: ReactNode
  action?: ReactNode
}) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-md border border-dashed border-line bg-surface px-6 py-12 text-center">
      <span className="flex size-12 items-center justify-center rounded-pill bg-primary-soft text-primary">
        <Icon size={24} strokeWidth={1.5} aria-hidden="true" />
      </span>
      <h2 className="text-h4">{title}</h2>
      <p className="max-w-md text-body-sm text-ink-muted">{children}</p>
      {action}
    </div>
  )
}
