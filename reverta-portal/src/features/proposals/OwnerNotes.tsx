import { MessageSquareText } from 'lucide-react'

import type { Proposal } from '../../api/types'
import { timeAgo } from '../../lib/format'
import { notesOnCurrent, type Viewer } from './proposal'

// What the owner wants changed in the current version.
export function OwnerNotes({ proposal, viewer }: { proposal: Proposal; viewer: Viewer }) {
  const notes = notesOnCurrent(proposal)
  if (proposal.status !== 'changes_requested' || notes.length === 0) return null

  return (
    <section aria-label={viewer === 'owner' ? 'Your note' : 'The owner’s note'} className="flex gap-3 rounded-md bg-warning-soft p-4 md:px-6">
      <MessageSquareText size={24} strokeWidth={1.5} aria-hidden="true" className="shrink-0 text-warning" />
      <div className="flex min-w-0 flex-col gap-3">
        <h3 className="text-label">{viewer === 'owner' ? 'You asked for changes' : 'The owner asked for changes'}</h3>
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
