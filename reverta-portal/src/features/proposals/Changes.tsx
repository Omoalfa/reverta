import { ArrowRight } from 'lucide-react'

import type { ProposalTerms } from '../../api/types'
import { changesBetween } from './proposal'

// What one version of a proposal changed from the one before.
export function Changes({ before, after }: { before: ProposalTerms; after: Partial<ProposalTerms> }) {
  const changes = changesBetween(before, after)

  return (
    <div className="flex flex-col gap-2 rounded-sm border border-line p-3 text-body-sm">
      <p className="text-label">What changed</p>
      {changes.length === 0 && <p className="text-ink-muted">Nothing yet.</p>}
      <dl className="flex flex-col gap-2">
        {changes.map(({ name, from, to }) => (
          <div key={name} className="flex flex-col">
            <dt className="text-ink-muted">{name}</dt>
            <dd className="flex flex-wrap items-center gap-x-2 wrap-anywhere rv-figure">
              {to === undefined ? (
                'Rewritten'
              ) : (
                <>
                  <span className="sr-only">From</span>
                  <del className="text-ink-muted">{from}</del>
                  <ArrowRight size={16} strokeWidth={1.5} aria-hidden="true" className="text-ink-muted" />
                  <span className="sr-only">to</span>
                  <ins className="text-label no-underline">{to}</ins>
                </>
              )}
            </dd>
          </div>
        ))}
      </dl>
    </div>
  )
}
