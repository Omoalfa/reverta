import { Link, useParams } from 'react-router'

import type { Property, Proposal } from '../../api/types'
import { Notice } from '../../components/Notice'
import { isOpenToDevelopers } from '../properties/property'
import { AgreementLink } from './AgreementLink'
import { AnswerProposal } from './AnswerProposal'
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
            actions={
              proposal.status === 'accepted' ? (
                <AgreementLink proposal={proposal} />
              ) : (
                isOpen(proposal) && listed && <AnswerProposal proposal={proposal} developer={developer} />
              )
            }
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
    return (
      <Notice tone="info">
        {property.status === 'in_talks'
          ? 'On hold while you settle the agreement on the proposal you accepted. If those talks end, you can answer this one.'
          : 'Your listing isn’t open to developers right now, so this proposal is on hold until the title is verified.'}
      </Notice>
    )
  }

  switch (proposal.status) {
    case 'changes_requested':
      return <Notice tone="info">You’ll get a notification when {developer} sends a new version. You can still accept these terms or turn them down.</Notice>
    case 'accepted':
      return <Notice tone="success">{property.status === 'in_talks' ? `You accepted this proposal. Nothing is binding until you and ${developer} sign the agreement.` : 'You accepted this proposal.'}</Notice>
    case 'rejected':
      return <Notice tone="info">You turned down this proposal. {proposal.reject_reason}</Notice>
    case 'withdrawn':
      return <Notice tone="info">{developer} withdrew this proposal.</Notice>
    default:
      return null
  }
}
