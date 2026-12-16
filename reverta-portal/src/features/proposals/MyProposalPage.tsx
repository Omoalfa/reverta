import { ArrowRight, FilePen } from 'lucide-react'
import { useState } from 'react'
import { Link, useParams } from 'react-router'

import type { Property, Proposal } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { Notice } from '../../components/Notice'
import { formatDate } from '../../lib/format'
import { isOpenToDevelopers } from '../properties/property'
import { Location } from '../properties/PropertySummary'
import { AgreementLink } from './AgreementLink'
import { useWithdrawProposal } from './api'
import { LoadedProposal } from './LoadedProposal'
import { OwnerNotes } from './OwnerNotes'
import { isOpen, myProposals, sentAt } from './proposal'
import { ProposalDetail, ProposalSkeleton } from './ProposalDetail'

export function MyProposalPage() {
  return (
    <LoadedProposal id={Number(useParams().id)} back={myProposals} skeleton={<ProposalSkeleton />}>
      {(proposal, property) => <MyProposal proposal={proposal} property={property} />}
    </LoadedProposal>
  )
}

function MyProposal({ proposal, property }: { proposal: Proposal; property: Property }) {
  const listed = isOpenToDevelopers(property)

  return (
    <ProposalDetail
      proposal={proposal}
      viewer="developer"
      back={myProposals}
      title={property.title}
      subtitle={<Location property={property} />}
      actions={
        proposal.status === 'accepted' ? (
          <AgreementLink proposal={proposal} />
        ) : isOpen(proposal) && (
          <>
            <Withdraw proposal={proposal} />
            {listed && (
              <Link
                to={`/dev/proposals/${proposal.id}/revise`}
                className={`rv-btn h-11 md:h-10 ${proposal.status === 'changes_requested' ? 'rv-btn-primary' : ''}`}
              >
                <FilePen size={20} strokeWidth={1.5} aria-hidden="true" />
                Revise
              </Link>
            )}
          </>
        )
      }
      notice={
        <>
          <OwnerNotes proposal={proposal} viewer="developer" />
          <Standing proposal={proposal} property={property} />
        </>
      }
      termsLink={
        listed && (
          <Link to={`/dev/properties/${property.id}`} className="flex w-fit items-center gap-1 text-label text-primary hover:underline">
            View the property
            <ArrowRight size={16} strokeWidth={1.5} aria-hidden="true" />
          </Link>
        )
      }
    />
  )
}

// What the status means for the developer, where the owner's note doesn't already say it.
function Standing({ proposal, property }: { proposal: Proposal; property: Property }) {
  if (isOpen(proposal) && !isOpenToDevelopers(property)) {
    return (
      <Notice tone="info">
        {property.status === 'in_talks'
          ? 'On hold: the owner is settling an agreement with another developer. If those talks end, they can come back to yours.'
          : 'This property isn’t open to developers right now, so you can’t revise your proposal. Its title may be back under review.'}
      </Notice>
    )
  }

  switch (proposal.status) {
    case 'pending':
      return <Notice tone="info">With the owner since {formatDate(sentAt(proposal))}. You’ll get a notification when they answer.</Notice>
    case 'accepted':
      return <Notice tone="success">The owner accepted your proposal.{property.status === 'in_talks' && ' Nothing is binding until you both sign the agreement.'}</Notice>
    case 'rejected':
      return <Notice tone="danger">The owner turned down your proposal. {proposal.reject_reason ?? 'They didn’t give a reason.'}</Notice>
    default:
      return null
  }
}

function Withdraw({ proposal }: { proposal: Proposal }) {
  const [open, setOpen] = useState(false)
  const withdraw = useWithdrawProposal(proposal.id)

  return (
    <>
      <button
        type="button"
        onClick={() => {
          withdraw.reset()
          setOpen(true)
        }}
        className="rv-btn rv-btn-danger h-11 md:h-10"
      >
        Withdraw
      </button>
      <ConfirmDialog
        title="Withdraw this proposal?"
        open={open}
        onClose={() => setOpen(false)}
        onConfirm={() => withdraw.mutate()}
        confirmLabel={withdraw.isPending ? 'Withdrawing…' : 'Withdraw proposal'}
        cancelLabel="Keep it"
        busy={withdraw.isPending}
        error={withdraw.error}
      >
        The owner can no longer accept it, and this can’t be undone. You can send a new proposal while the property is open.
      </ConfirmDialog>
    </>
  )
}
