import { FilePen, MessageSquareText, Send, Undo2, type LucideIcon } from 'lucide-react'

import type { Proposal, ProposalEvent } from '../../api/types'
import { formatDate } from '../../lib/format'
import { Changes } from './Changes'
import { TermsList } from './TermsList'

const steps: Record<ProposalEvent['type'], { icon: LucideIcon; title: (version: number) => string }> = {
  submitted: { icon: Send, title: () => 'You sent the proposal' },
  revised: { icon: FilePen, title: (version) => `You sent version ${version}` },
  changes_requested: { icon: MessageSquareText, title: (version) => `The owner asked for changes to version ${version}` },
  withdrawn: { icon: Undo2, title: () => 'You withdrew the proposal' },
}

// Everything that happened to a proposal, newest first.
export function History({ proposal }: { proposal: Proposal }) {
  const { history } = proposal

  return (
    <section className="flex flex-col gap-4">
      <h3 className="text-h4">History</h3>
      <ol className="flex flex-col">
        {history
          .map((event, i) => ({ event, before: history.slice(0, i).findLast((earlier) => earlier.terms)?.terms }))
          .reverse()
          .map(({ event, before }, i) => {
            const { icon: Icon, title } = steps[event.type]
            return (
              <li key={history.length - i} className="group relative flex gap-4 pb-6 last:pb-0">
                <span aria-hidden="true" className="absolute top-10 bottom-0 left-5 w-px bg-line group-last:hidden" />
                <span
                  aria-hidden="true"
                  className="grid size-10 shrink-0 place-items-center rounded-pill bg-primary-soft text-primary"
                >
                  <Icon size={20} strokeWidth={1.5} />
                </span>
                <div className="flex min-w-0 flex-1 flex-col gap-3 pt-0.5">
                  <div>
                    <p className="text-label">{title(event.version)}</p>
                    <time dateTime={event.at} className="text-body-sm text-ink-muted">
                      {formatDate(event.at)}
                    </time>
                  </div>
                  {event.note && (
                    <blockquote className="border-l-2 border-line pl-3 text-body whitespace-pre-line wrap-anywhere">{event.note}</blockquote>
                  )}
                  {event.terms && before && <Changes before={before} after={event.terms} />}
                  {event.terms && event.version !== proposal.version && <PastVersion event={event} />}
                </div>
              </li>
            )
          })}
      </ol>
    </section>
  )
}

function PastVersion({ event: { terms, version, at } }: { event: ProposalEvent }) {
  if (!terms) return null

  return (
    <details className="rounded-sm border border-line">
      <summary className="cursor-pointer p-3 text-label text-primary">See version {version} in full</summary>
      <div className="flex flex-col gap-4 border-t border-line p-4">
        <TermsList terms={terms} from={new Date(at)} />
        <p className="text-body-sm whitespace-pre-line wrap-anywhere">{terms.development_plan}</p>
      </div>
    </details>
  )
}
