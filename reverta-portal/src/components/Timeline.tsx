import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'

import { formatDate } from '../lib/format'

export type TimelineStep = { icon: LucideIcon; title: string; at: string; note?: string; detail?: ReactNode }

// What happened, oldest step first in `steps` and newest first on screen.
export function Timeline({ steps }: { steps: TimelineStep[] }) {
  return (
    <ol className="flex flex-col">
      {steps
        .map(({ icon: Icon, title, at, note, detail }, i) => (
          <li key={i} className="group relative flex gap-4 pb-6 last:pb-0">
            <span aria-hidden="true" className="absolute top-10 bottom-0 left-5 w-px bg-line group-last:hidden" />
            <span aria-hidden="true" className="grid size-10 shrink-0 place-items-center rounded-pill bg-primary-soft text-primary">
              <Icon size={20} strokeWidth={1.5} />
            </span>
            <div className="flex min-w-0 flex-1 flex-col gap-3 pt-0.5">
              <div>
                <p className="text-label">{title}</p>
                <time dateTime={at} className="text-body-sm text-ink-muted">
                  {formatDate(at)}
                </time>
              </div>
              {note && <blockquote className="border-l-2 border-line pl-3 text-body whitespace-pre-line wrap-anywhere">{note}</blockquote>}
              {detail}
            </div>
          </li>
        ))
        .reverse()}
    </ol>
  )
}
