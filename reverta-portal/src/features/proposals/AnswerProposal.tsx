import { Check, MessageSquareText } from 'lucide-react'
import { useState } from 'react'

import type { Proposal } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { formatNaira, plural } from '../../lib/format'
import { useAcceptProposal, useRejectProposal, useRequestChanges } from './api'
import { NoteDialog } from './NoteDialog'
import { ownerReturn } from './proposal'

type Choice = 'accept' | 'change' | 'reject'

// The owner's three answers to an open proposal.
export function AnswerProposal({ proposal, developer }: { proposal: Proposal; developer: string }) {
  // Which dialog is open, and the version on screen when it opened. A newer version arriving behind it isn't
  // what the owner is answering, so the server refuses and asks them to read it first.
  const [answering, setAnswering] = useState<{ choice: Choice; version: number } | null>(null)
  const accept = useAcceptProposal(proposal.id)
  const change = useRequestChanges(proposal.id)
  const reject = useRejectProposal(proposal.id)
  const asked = proposal.status === 'changes_requested'

  const start = (choice: Choice) => {
    for (const answer of [accept, change, reject]) answer.reset()
    setAnswering({ choice, version: proposal.version })
  }
  const close = () => setAnswering(null)
  const versionFor = (choice: Choice) => (answering?.choice === choice ? answering.version : null)

  return (
    <>
      <button type="button" onClick={() => start('reject')} className="rv-btn rv-btn-danger h-11 justify-center max-sm:flex-1 md:h-10">
        Reject
      </button>
      <button type="button" onClick={() => start('change')} className="rv-btn h-11 justify-center max-sm:flex-1 md:h-10">
        <MessageSquareText size={20} strokeWidth={1.5} aria-hidden="true" />
        {asked ? 'Add another note' : 'Ask for changes'}
      </button>
      <button type="button" onClick={() => start('accept')} className="rv-btn rv-btn-primary h-11 justify-center max-sm:w-full md:h-10">
        <Check size={20} strokeWidth={1.5} aria-hidden="true" />
        Accept
      </button>

      <ConfirmDialog
        title={`Accept ${developer}’s proposal?`}
        open={versionFor('accept') !== null}
        onClose={close}
        onConfirm={() => answering && accept.mutate(answering.version)}
        confirmLabel={accept.isPending ? 'Accepting…' : 'Accept proposal'}
        cancelLabel="Not yet"
        tone="primary"
        busy={accept.isPending}
        error={accept.error}
      >
        <span className="block text-ink">
          {proposal.upfront_payment_kobo ? formatNaira(proposal.upfront_payment_kobo) : 'Nothing'} upfront, {ownerReturn(proposal) ? `${ownerReturn(proposal)} for you` : 'no units or rent share'}, and a lease of {plural(proposal.lease_years, 'year')}.
        </span>
        <span className="mt-2 block">
          This fixes the terms. Next, you and {developer} settle the agreement, and nothing is binding until you both sign it.
          Until then your listing is hidden and other proposals are on hold.
        </span>
      </ConfirmDialog>

      <NoteDialog
        title={asked ? 'Add another note' : 'Ask for changes'}
        version={versionFor('change')}
        onClose={close}
        answer={change}
        label={`What should ${developer} change?`}
        placeholder="Make the lease 20 years and my share 35%, and I’m happy with the rest."
        hint="Say what would make you accept. They can change their terms and send a new version."
        required="Write what you’d like changed."
        submitLabel="Send note"
      />

      <NoteDialog
        title={`Reject ${developer}’s proposal?`}
        version={versionFor('reject')}
        onClose={close}
        answer={reject}
        label="Why are you turning it down?"
        placeholder="The lease is longer than I can agree to."
        hint={`${developer} will see this. You can’t undo it, but they can send a new proposal. To keep talking, ask for changes instead.`}
        submitLabel="Reject proposal"
        danger
      />
    </>
  )
}
