import { useState } from 'react'
import { Navigate, useNavigate, useParams } from 'react-router'

import type { Property, Proposal } from '../../api/types'
import { isOpenToDevelopers } from '../properties/property'
import { useReviseProposal } from './api'
import { LoadedProposal } from './LoadedProposal'
import { OwnerNotes } from './OwnerNotes'
import { isOpen, myProposals } from './proposal'
import { ProposalForm } from './ProposalForm'
import { ProposeSkeleton } from './ProposePage'

export function RevisePage() {
  return (
    <LoadedProposal id={Number(useParams().id)} back={myProposals} skeleton={<ProposeSkeleton />}>
      {(proposal, property) =>
        // Nothing to revise once it's settled or the listing closes. The proposal's page says why.
        isOpen(proposal) && isOpenToDevelopers(property) ? (
          <Revise proposal={proposal} property={property} />
        ) : (
          <Navigate to={`/dev/proposals/${proposal.id}`} replace />
        )
      }
    </LoadedProposal>
  )
}

function Revise({ proposal, property }: { proposal: Proposal; property: Property }) {
  const navigate = useNavigate()
  // The version the form started from. A background refresh mustn't swap it under the developer's edits.
  const [editing] = useState(proposal)
  const submit = useReviseProposal(editing.id, editing.version)
  const page = `/dev/proposals/${proposal.id}`

  return (
    <ProposalForm
      property={property}
      back={{ to: page, label: 'Back to the proposal' }}
      previous={editing}
      notice={<OwnerNotes proposal={proposal} viewer="developer" />}
      submit={submit}
      submitLabel={`Send version ${editing.version + 1}`}
      onSent={() => navigate(page, { replace: true })}
    />
  )
}
