import type { Proposal } from '../../api/types'

// A proposal's status in the developer's words.
const badges: Record<Proposal['status'], [string, string]> = {
  pending: ['With the owner', 'rv-badge-info'],
  changes_requested: ['Changes requested', 'rv-badge-warning'],
  accepted: ['Accepted', 'rv-badge-success'],
  rejected: ['Rejected', 'rv-badge-danger'],
  withdrawn: ['Withdrawn', ''],
}

export function ProposalBadge({ status }: { status: Proposal['status'] }) {
  const [text, tone] = badges[status]

  return <span className={`rv-badge whitespace-nowrap ${tone}`}>{text}</span>
}
