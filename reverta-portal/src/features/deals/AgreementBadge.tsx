import type { Stage } from './agreement'

export function AgreementBadge({ stage, other }: { stage: Stage; other: string }) {
  const [text, tone] = {
    ended: ['Talks ended', ''],
    signed: ['Signed', 'rv-badge-success'],
    undated: ['Needs a start date', 'rv-badge-warning'],
    mine: ['Waiting for you', 'rv-badge-warning'],
    theirs: [`With ${other}`, 'rv-badge-info'],
    settled: ['Agreed by both', 'rv-badge-success'],
  }[stage]

  return <span className={`rv-badge max-w-full ${tone}`}>{text}</span>
}
