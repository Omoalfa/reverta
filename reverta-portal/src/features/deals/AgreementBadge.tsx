import type { Deal } from '../../api/types'
import type { Stage } from './agreement'

export function AgreementBadge({ deal, stage, other }: { deal: Deal; stage: Stage; other: string }) {
  const [text, tone] = {
    ended: ['Talks ended', ''],
    signed: [{ construction: 'In construction', leasing: 'Ready to let', handed_over: 'Handed over' }[deal.status as string] ?? 'Signed', 'rv-badge-success'],
    undated: ['Needs a start date', 'rv-badge-warning'],
    mine: ['Waiting for you', 'rv-badge-warning'],
    theirs: [`With ${other}`, 'rv-badge-info'],
    settled: ['Agreed by both', 'rv-badge-success'],
  }[stage]

  return <span className={`rv-badge max-w-full ${tone}`}>{text}</span>
}
