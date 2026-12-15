import { Check, FilePen, MessageSquareText, Send, Undo2, X, type LucideIcon } from 'lucide-react'

import type { Proposal, ProposalEvent } from '../../api/types'
import { formatDate } from '../../lib/format'
import { Changes } from './Changes'
import type { Viewer } from './proposal'
import { TermsList } from './TermsList'

const icons: Record<ProposalEvent['type'], LucideIcon> = {
  submitted: Send,
  revised: FilePen,
  changes_requested: MessageSquareText,
  withdrawn: Undo2,
  accepted: Check,
  rejected: X,
}

function describe({ type, version }: ProposalEvent, owner: string, developer: string) {
  switch (type) {
    case 'submitted':
      return `${developer} sent the proposal`
    case 'revised':
      return `${developer} sent version ${version}`
    case 'changes_requested':
      return `${owner} asked for changes to version ${version}`
    case 'withdrawn':
      return `${developer} withdrew the proposal`
    case 'accepted':
      return `${owner} accepted version ${version}`
    case 'rejected':
      return `${owner} turned down version ${version}`
  }
}

// Everything that happened to a proposal, newest first.
export function History({ proposal, viewer }: { proposal: Proposal; viewer: Viewer }) {
  const { history } = proposal
  const owner = viewer === 'owner' ? 'You' : 'The owner'
  const developer = viewer === 'developer' ? 'You' : (proposal.developer?.name ?? 'The developer')

  return (
    <section className="flex flex-col gap-4">
      <h3 className="text-h4">History</h3>
      <ol className="flex flex-col">
        {history
          .map((event, i) => ({ event, before: history.slice(0, i).findLast((earlier) => earlier.terms)?.terms }))
          .reverse()
          .map(({ event, before }, i) => {
            const Icon = icons[event.type]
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
                    <p className="text-label">{describe(event, owner, developer)}</p>
                    <time dateTime={event.at} className="text-body-sm text-ink-muted">
                      {formatDate(event.at)}
                    </time>
                  </div>
                  {event.note && (
                    <blockquote className="border-l-2 border-line pl-3 text-body whitespace-pre-line wrap-anywhere">{event.note}</blockquote>
                  )}
                  {event.terms && before && <Changes before={before} after={event.terms} />}
                  {event.terms && event.version !== proposal.version && <PastVersion event={event} viewer={viewer} />}
                </div>
              </li>
            )
          })}
      </ol>
    </section>
  )
}

function PastVersion({ event: { terms, version, at }, viewer }: { event: ProposalEvent; viewer: Viewer }) {
  if (!terms) return null

  return (
    <details className="rounded-sm border border-line">
      <summary className="cursor-pointer p-3 text-label text-primary">See version {version} in full</summary>
      <div className="flex flex-col gap-4 border-t border-line p-4">
        <TermsList terms={terms} from={new Date(at)} viewer={viewer} />
        <p className="text-body-sm whitespace-pre-line wrap-anywhere">{terms.development_plan}</p>
      </div>
    </details>
  )
}
