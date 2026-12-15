import { MessageSquareText } from 'lucide-react'

import type { Proposal } from '../../api/types'
import { timeAgo } from '../../lib/format'
import { notesOnCurrent } from './proposal'

// What the owner wants changed before they accept.
export function OwnerNotes({ proposal }: { proposal: Proposal }) {
  const notes = notesOnCurrent(proposal)
  if (proposal.status !== 'changes_requested' || notes.length === 0) return null

  return (
    <section aria-label="The owner’s note" className="flex gap-3 rounded-md bg-warning-soft p-4 md:px-6">
      <MessageSquareText size={24} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-warning" />
      <div className="flex min-w-0 flex-col gap-3">
        <h3 className="text-label">The owner asked for changes</h3>
        {notes.map((event) => (
          <div key={event.at} className="flex flex-col gap-1">
            <p className="text-body whitespace-pre-line wrap-anywhere">{event.note}</p>
            <p className="text-body-sm text-ink-muted">{timeAgo(event.at)}</p>
          </div>
        ))}
      </div>
    </section>
  )
}
