import { ArrowLeft, ArrowRight, CircleAlert, CircleCheck, FilePen, Info, type LucideIcon } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'

import type { Property, Proposal } from '../../api/types'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { Skeleton } from '../../components/Skeleton'
import { formatDate } from '../../lib/format'
import { isOpenToDevelopers } from '../properties/property'
import { Location } from '../properties/PropertySummary'
import { useWithdrawProposal } from './api'
import { History } from './History'
import { LoadedProposal } from './LoadedProposal'
import { OwnerNotes } from './OwnerNotes'
import { isOpen, sentAt } from './proposal'
import { ProposalBadge } from './ProposalBadge'
import { TermsList } from './TermsList'

export function MyProposalPage() {
  return (
    <LoadedProposal skeleton={<ProposalSkeleton />}>
      {(proposal, property) => <MyProposal proposal={proposal} property={property} />}
    </LoadedProposal>
  )
}

function MyProposal({ proposal, property }: { proposal: Proposal; property: Property }) {
  const listed = isOpenToDevelopers(property)

  return (
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to="/dev/proposals" className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          My proposals
        </Link>
        <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-4">
          <div className="flex min-w-0 flex-col gap-2">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <h2 className="text-h3 wrap-anywhere md:text-h2">{property.title}</h2>
              <ProposalBadge status={proposal.status} />
            </div>
            <Location property={property} />
          </div>
          {isOpen(proposal) && (
            <div className="flex flex-wrap gap-3">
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
            </div>
          )}
        </div>
      </header>

      <OwnerNotes proposal={proposal} />
      <Standing proposal={proposal} listed={listed} />

      <div className="grid items-start gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <aside
          aria-label="Current terms"
          className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5 md:sticky md:top-22 md:col-start-2 md:row-start-1"
        >
          <div className="flex items-baseline justify-between gap-3">
            <h3 className="text-h4">Your terms</h3>
            <span className="text-body-sm text-ink-muted rv-figure">Version {proposal.version}</span>
          </div>
          <TermsList terms={proposal} from={new Date(sentAt(proposal))} />
          {listed && (
            <Link to={`/dev/properties/${property.id}`} className="flex w-fit items-center gap-1 text-label text-primary hover:underline">
              View the property
              <ArrowRight size={16} strokeWidth={1.5} aria-hidden="true" />
            </Link>
          )}
        </aside>

        <div className="flex min-w-0 flex-col gap-8 md:col-start-1 md:row-start-1">
          <section className="flex flex-col gap-2">
            <h3 className="text-h4">Development plan</h3>
            <p className="text-body whitespace-pre-line wrap-anywhere">{proposal.development_plan}</p>
          </section>
          <History proposal={proposal} />
        </div>
      </div>
    </article>
  )
}

// What the status means for the developer, where the owner's note doesn't already say it.
function Standing({ proposal, listed }: { proposal: Proposal; listed: boolean }) {
  if (isOpen(proposal) && !listed) {
    return (
      <Notice icon={Info} tone="bg-info-soft" iconTone="text-info">
        This property isn’t open to developers right now, so you can’t revise your proposal. Its title may be back under review.
      </Notice>
    )
  }

  switch (proposal.status) {
    case 'pending':
      return (
        <Notice icon={Info} tone="bg-info-soft" iconTone="text-info">
          With the owner since {formatDate(sentAt(proposal))}. You’ll get a notification when they answer.
        </Notice>
      )
    case 'accepted':
      return (
        <Notice icon={CircleCheck} tone="bg-success-soft" iconTone="text-success">
          The owner accepted your proposal.
        </Notice>
      )
    case 'rejected':
      return (
        <Notice icon={CircleAlert} tone="bg-danger-soft" iconTone="text-danger">
          The owner turned down your proposal. {proposal.reject_reason ?? 'They didn’t give a reason.'}
        </Notice>
      )
    default:
      return null
  }
}

function Notice({ icon: Icon, tone, iconTone, children }: { icon: LucideIcon; tone: string; iconTone: string; children: ReactNode }) {
  return (
    <p className={`flex gap-3 rounded-md p-4 text-body-sm wrap-anywhere md:px-6 ${tone}`}>
      <Icon size={20} strokeWidth={1.5} aria-hidden="true" className={`shrink-0 ${iconTone}`} />
      {children}
    </p>
  )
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

function ProposalSkeleton() {
  return (
    <div role="status" aria-label="Loading the proposal" className="flex flex-col gap-6">
      <Skeleton className="h-5 w-28" />
      <Skeleton className="h-9 w-1/2" />
      <Skeleton className="h-14 rounded-md" />
      <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <Skeleton className="h-80 rounded-md" />
        <Skeleton className="h-80 rounded-md" />
      </div>
    </div>
  )
}
