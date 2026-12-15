import { Check, Send, ShieldCheck } from 'lucide-react'
import { Link, useLocation } from 'react-router'

import type { Property, Proposal } from '../../../api/types'
import { formatDate, label } from '../../../lib/format'
import { sentAt } from '../../proposals/proposal'
import { TermsList } from '../../proposals/TermsList'
import { FactsCard, PropertyDetail, PropertyDetailSkeleton } from '../PropertyDetail'
import { OpenListing } from './OpenListing'

// A listing in full, as a developer weighing a proposal sees it.
export function ListingPage() {
  return (
    <OpenListing skeleton={<PropertyDetailSkeleton />}>
      {(property, back) => <Listing property={property} back={back} />}
    </OpenListing>
  )
}

function Listing({ property, back }: { property: Property; back: string }) {
  const { state } = useLocation()

  return (
    <PropertyDetail
      property={property}
      back={{ to: back, label: 'Browse properties' }}
      aside={
        <>
          <FactsCard property={property} wantedLabel="Owner wants">
            {!property.my_proposal && (
              <Link to={`/dev/properties/${property.id}/propose`} state={state} className="rv-btn rv-btn-primary h-11 justify-center">
                Submit proposal
              </Link>
            )}
          </FactsCard>
          {property.my_proposal && <MyProposal proposal={property.my_proposal} />}
          <TitleCheck property={property} />
        </>
      }
      terms={{ title: 'What the owner hopes for', empty: 'The owner hasn’t named any terms. Propose what works for you.' }}
    />
  )
}

function MyProposal({ proposal }: { proposal: Proposal }) {
  const asked = proposal.status === 'changes_requested'

  return (
    <section aria-label="Your proposal" className="flex flex-col gap-4 rounded-md border border-primary bg-surface p-5">
      <div className="flex flex-col gap-1">
        <h3 className="flex items-center gap-2 text-label">
          <Send size={20} strokeWidth={1.5} aria-hidden="true" className="text-primary" />
          {asked ? 'The owner asked for changes' : 'Your proposal is with the owner'}
        </h3>
        <p className="text-body-sm text-ink-muted">
          {asked ? 'Read their note and send a new version.' : `Sent ${formatDate(sentAt(proposal))}. You’ll get a notification when they answer.`}
        </p>
      </div>
      <TermsList terms={proposal} from={new Date(sentAt(proposal))} />
      <Link to={`/dev/proposals/${proposal.id}`} className={`rv-btn h-11 justify-center ${asked ? 'rv-btn-primary' : ''}`}>
        {asked ? 'Read the note' : 'View proposal'}
      </Link>
    </section>
  )
}

function TitleCheck({ property }: { property: Property }) {
  return (
    <div className="flex flex-col gap-3 rounded-md border border-line bg-surface p-5">
      <h3 className="flex items-center gap-2 text-label">
        <ShieldCheck size={20} strokeWidth={1.5} aria-hidden="true" className="text-success" />
        Title verified{property.title_reviewed_at && ` on ${formatDate(property.title_reviewed_at)}`}
      </h3>
      {property.document_types.length > 0 && (
        <>
          <p className="text-body-sm text-ink-muted">Documents Reverta checked:</p>
          <ul className="flex flex-col gap-1.5 text-body-sm">
            {property.document_types.map((type) => (
              <li key={type} className="flex items-center gap-2">
                <Check size={16} strokeWidth={2} aria-hidden="true" className="shrink-0 text-success" />
                {label(type)}
              </li>
            ))}
          </ul>
        </>
      )}
      <p className="text-body-sm text-ink-muted">The files stay private to the owner and Reverta.</p>
    </div>
  )
}
