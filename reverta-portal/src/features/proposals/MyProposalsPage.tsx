import { FileText } from 'lucide-react'
import { Link, useSearchParams } from 'react-router'

import type { Property, Proposal } from '../../api/types'
import { EmptyState } from '../../components/EmptyState'
import { Pagination } from '../../components/Pagination'
import { Skeleton } from '../../components/Skeleton'
import { formatDate, formatNaira, plural } from '../../lib/format'
import { Cover, Location } from '../properties/PropertySummary'
import { useMyProposals } from './api'
import { notesOnCurrent, ownerReturn, sentAt } from './proposal'
import { ProposalBadge } from './ProposalBadge'

export function MyProposalsPage() {
  // In the URL, so coming back from a proposal lands on the same page of the list.
  const [params, setParams] = useSearchParams()
  const proposals = useMyProposals(Math.max(1, Number(params.get('page')) || 1))

  if (proposals.isPending) return <ProposalsSkeleton />
  if (proposals.isError) {
    return (
      <p role="alert" className="rounded-sm bg-danger-soft p-4 text-body-sm text-danger">
        Your proposals didn’t load. Check your connection and refresh the page.
      </p>
    )
  }

  const { data, total, current_page, last_page } = proposals.data
  if (total === 0) {
    return (
      <EmptyState
        icon={FileText}
        title="No proposals yet"
        action={
          <Link to="/dev/properties" className="rv-btn rv-btn-primary">
            Browse properties
          </Link>
        }
      >
        Find a property with a verified title and tell its owner what you’d build. Your proposals and the owners’ answers
        will be here.
      </EmptyState>
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <p className="text-body-sm text-ink-muted rv-figure">{plural(total, 'proposal')}</p>
      <ul className="flex flex-col gap-4">
        {data.map((proposal) => proposal.property && (
          <li key={proposal.id}>
            <ProposalCard proposal={proposal} property={proposal.property} />
          </li>
        ))}
      </ul>
      <Pagination page={current_page} lastPage={last_page} onChange={(page) => setParams({ page: String(page) })} />
    </div>
  )
}

function ProposalCard({ proposal, property }: { proposal: Proposal; property: Property }) {
  const terms = [
    ['Upfront payment', formatNaira(proposal.upfront_payment_kobo)],
    ['Owner gets', ownerReturn(proposal) ?? (proposal.upfront_payment_kobo ? 'Upfront only' : 'Building only')],
    ['Lease', plural(proposal.lease_years, 'year')],
  ]

  return (
    <article className="relative grid overflow-hidden rounded-md border border-line bg-surface transition-colors hover:border-primary has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-(--focus-ring) sm:grid-cols-[200px_minmax(0,1fr)]">
      <div className="hidden sm:grid sm:[&>div]:aspect-auto sm:[&>div]:border-r sm:[&>div]:border-b-0">
        <Cover property={property} />
      </div>
      <div className="flex min-w-0 flex-col gap-4 p-4 md:p-5">
        <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
          <div className="flex min-w-0 flex-col gap-1">
            <h2 className="text-h4 wrap-anywhere">
              {/* The link covers the whole card, so the card is one target. */}
              <Link to={`/dev/proposals/${proposal.id}`} className="after:absolute after:inset-0 focus:outline-none">
                {property.title}
              </Link>
            </h2>
            <Location property={property} />
          </div>
          <ProposalBadge status={proposal.status} viewer="developer" />
        </div>
        <dl className="flex flex-wrap gap-x-5 gap-y-2 sm:gap-x-8">
          {terms.map(([name, value]) => (
            <div key={name}>
              <dt className="text-body-sm text-ink-muted">{name}</dt>
              <dd className="text-label rv-figure">{value}</dd>
            </div>
          ))}
        </dl>
        <p className="line-clamp-2 border-t border-line pt-3 text-body-sm text-ink-muted wrap-anywhere">
          <Standing proposal={proposal} />
        </p>
      </div>
    </article>
  )
}

// The one line that says where this proposal has got to.
function Standing({ proposal }: { proposal: Proposal }) {
  const sent = `${proposal.version > 1 ? `Version ${proposal.version} sent` : 'Sent'} ${formatDate(sentAt(proposal))}.`

  switch (proposal.status) {
    case 'changes_requested':
      return (
        <>
          <span className="text-label text-warning">The owner’s note: </span>
          {notesOnCurrent(proposal).at(-1)?.note}
        </>
      )
    case 'rejected':
      return <>{proposal.reject_reason ?? sent}</>
    case 'withdrawn':
      return <>You withdrew this proposal.</>
    case 'accepted':
      return <>The owner accepted your proposal.</>
    default:
      return <>{sent} Waiting for the owner’s answer.</>
  }
}

function ProposalsSkeleton() {
  return (
    <div role="status" aria-label="Loading your proposals" className="flex flex-col gap-6">
      <Skeleton className="h-5 w-24" />
      <div className="flex flex-col gap-4">
        {Array.from({ length: 3 }, (_, i) => (
          <Skeleton key={i} className="h-48 rounded-md" />
        ))}
      </div>
    </div>
  )
}
