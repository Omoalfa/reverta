import { ArrowLeft } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'

import type { Proposal } from '../../api/types'
import { Skeleton } from '../../components/Skeleton'
import { History } from './History'
import { sentAt, type Viewer } from './proposal'
import { ProposalBadge } from './ProposalBadge'
import { TermsList } from './TermsList'

// A proposal in full. The developer's page and the owner's share this layout and differ in what they put in it.
export function ProposalDetail({
  proposal,
  viewer,
  back,
  title,
  subtitle,
  actions,
  notice,
  termsLink,
}: {
  proposal: Proposal
  viewer: Viewer
  back: { to: string; label: string }
  title: string
  subtitle: ReactNode
  actions?: ReactNode
  notice?: ReactNode
  termsLink?: ReactNode
}) {
  return (
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-3">
        <Link to={back.to} className="flex w-fit items-center gap-1 text-body-sm text-ink-muted hover:text-primary">
          <ArrowLeft size={16} strokeWidth={1.5} aria-hidden="true" />
          {back.label}
        </Link>
        <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-4">
          <div className="flex min-w-0 flex-col gap-2">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <h2 className="text-h3 wrap-anywhere md:text-h2">{title}</h2>
              <ProposalBadge status={proposal.status} viewer={viewer} />
            </div>
            {subtitle}
          </div>
          {actions && <div className="flex flex-wrap gap-3 max-sm:w-full">{actions}</div>}
        </div>
      </header>

      {notice}

      <div className="grid items-start gap-6 md:grid-cols-[minmax(0,1fr)_320px] md:gap-8">
        <aside
          aria-label="Current terms"
          className="flex flex-col gap-5 rounded-md border border-line bg-surface p-5 md:sticky md:top-22 md:col-start-2 md:row-start-1"
        >
          <div className="flex items-baseline justify-between gap-3">
            <h3 className="text-h4">{viewer === 'developer' ? 'Your terms' : 'Their terms'}</h3>
            <span className="text-body-sm text-ink-muted rv-figure">Version {proposal.version}</span>
          </div>
          <TermsList terms={proposal} from={new Date(sentAt(proposal))} viewer={viewer} />
          {termsLink}
        </aside>

        <div className="flex min-w-0 flex-col gap-8 md:col-start-1 md:row-start-1">
          <section className="flex flex-col gap-2">
            <h3 className="text-h4">Development plan</h3>
            <p className="text-body whitespace-pre-line wrap-anywhere">{proposal.development_plan}</p>
          </section>
          <History proposal={proposal} viewer={viewer} />
        </div>
      </div>
    </article>
  )
}

export function ProposalSkeleton() {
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
