import type { Proposal } from '../../api/types'
import type { Viewer } from './proposal'

// An open proposal is amber to whoever it's waiting for, and blue to the other.
const open: Record<Viewer, Record<string, [string, string]>> = {
  developer: {
    pending: ['With the owner', 'rv-badge-info'],
    changes_requested: ['Changes requested', 'rv-badge-warning'],
  },
  owner: {
    pending: ['Waiting for you', 'rv-badge-warning'],
    changes_requested: ['With the developer', 'rv-badge-info'],
  },
}

const closed: Record<string, [string, string]> = {
  accepted: ['Accepted', 'rv-badge-success'],
  rejected: ['Rejected', 'rv-badge-danger'],
  withdrawn: ['Withdrawn', ''],
}

export function ProposalBadge({ status, viewer }: { status: Proposal['status']; viewer: Viewer }) {
  const [text, tone] = open[viewer][status] ?? closed[status]

  return <span className={`rv-badge whitespace-nowrap ${tone}`}>{text}</span>
}
