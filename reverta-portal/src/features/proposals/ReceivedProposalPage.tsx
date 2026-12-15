import { MessageSquareText } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router'

import { fieldErrors } from '../../api/client'
import type { Property, Proposal } from '../../api/types'
import { TextArea } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { Modal } from '../../components/Modal'
import { Notice } from '../../components/Notice'
import { isOpenToDevelopers } from '../properties/property'
import { useRequestChanges } from './api'
import { LoadedProposal } from './LoadedProposal'
import { OwnerNotes } from './OwnerNotes'
import { isOpen } from './proposal'
import { ProposalDetail, ProposalSkeleton } from './ProposalDetail'

// One proposal as the property's owner reads it.
export function ReceivedProposalPage() {
  const { id, proposalId } = useParams()
  const back = { to: `/owner/properties/${id}/proposals`, label: 'All proposals' }

  return (
    <LoadedProposal id={Number(proposalId)} back={back} skeleton={<ProposalSkeleton />}>
      {(proposal, property) => {
        const developer = proposal.developer?.name ?? 'The developer'
        const listed = isOpenToDevelopers(property)
        return (
          <ProposalDetail
            proposal={proposal}
            viewer="owner"
            back={back}
            title={developer}
            subtitle={
              <p className="text-body-sm text-ink-muted wrap-anywhere">
                For{' '}
                <Link to={`/owner/properties/${property.id}`} className="text-primary hover:underline">
                  {property.title}
                </Link>
              </p>
            }
            actions={isOpen(proposal) && listed && <AskForChanges proposal={proposal} developer={developer} />}
            notice={
              <>
                <OwnerNotes proposal={proposal} viewer="owner" />
                <Standing proposal={proposal} property={property} developer={developer} />
              </>
            }
          />
        )
      }}
    </LoadedProposal>
  )
}

function Standing({ proposal, property, developer }: { proposal: Proposal; property: Property; developer: string }) {
  if (isOpen(proposal) && !isOpenToDevelopers(property)) {
    return <Notice tone="info">Your listing isn’t open to developers right now, so this proposal is on hold until the title is verified.</Notice>
  }

  switch (proposal.status) {
    case 'changes_requested':
      return <Notice tone="info">You’ll get a notification when {developer} sends a new version. The terms here stay as they are until then.</Notice>
    case 'accepted':
      return <Notice tone="success">You accepted this proposal.</Notice>
    case 'rejected':
      return <Notice tone="danger">You turned down this proposal. {proposal.reject_reason}</Notice>
    case 'withdrawn':
      return <Notice tone="info">{developer} withdrew this proposal.</Notice>
    default:
      return null
  }
}

const maxNote = 1000

function AskForChanges({ proposal, developer }: { proposal: Proposal; developer: string }) {
  // The version on screen when the owner started writing. The dialog is open while this is set.
  const [version, setVersion] = useState<number | null>(null)
  const [note, setNote] = useState('')
  const [empty, setEmpty] = useState(false)
  const ask = useRequestChanges(proposal.id)
  const asked = proposal.status === 'changes_requested'

  const close = () => setVersion(null)

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    if (version === null) return
    if (!note.trim()) return setEmpty(true)

    ask.mutate(
      { version, note: note.trim() },
      {
        onSuccess: () => {
          setNote('')
          close()
        },
      },
    )
  }

  return (
    <>
      <button
        type="button"
        onClick={() => {
          ask.reset()
          setEmpty(false)
          setVersion(proposal.version)
        }}
        className={`rv-btn h-11 md:h-10 ${asked ? '' : 'rv-btn-primary'}`}
      >
        <MessageSquareText size={20} strokeWidth={1.5} aria-hidden="true" />
        {asked ? 'Add another note' : 'Ask for changes'}
      </button>
      <Modal title={asked ? 'Add another note' : 'Ask for changes'} open={version !== null} onClose={close}>
        <form onSubmit={onSubmit} noValidate className="flex flex-col gap-4">
          <TextArea
            label={`What should ${developer} change?`}
            autoFocus
            value={note}
            onChange={(e) => {
              setNote(e.target.value)
              setEmpty(false)
              if (ask.error) ask.reset()
            }}
            maxLength={maxNote}
            rows={5}
            placeholder="Make the lease 20 years and my share 35%, and I’m happy with the rest."
            hint="Say what would make you accept. They can change their terms and send a new version."
            errors={empty ? ['Write what you’d like changed.'] : fieldErrors(ask.error).note}
          />
          <FormError error={ask.error} />
          <div className="flex flex-col gap-3 sm:flex-row-reverse">
            <button type="submit" disabled={ask.isPending} className="rv-btn rv-btn-primary h-11 justify-center">
              {ask.isPending ? 'Sending…' : 'Send note'}
            </button>
            <button type="button" onClick={close} className="rv-btn h-11 justify-center">
              Cancel
            </button>
          </div>
        </form>
      </Modal>
    </>
  )
}
