import { Check, FilePen, FileText, Undo2, type LucideIcon } from 'lucide-react'

import type { AgreementEvent, Deal } from '../../api/types'
import { ChangeList } from '../../components/ChangeList'
import { Timeline, type TimelineStep } from '../../components/Timeline'
import type { Viewer } from '../proposals/proposal'
import { agreementChanges, endOfTalks } from './agreement'
import { AgreementDetail } from './AgreementDetail'

const icons: Record<AgreementEvent['type'], LucideIcon> = { drafted: FileText, revised: FilePen, agreed: Check }

// Everything that happened to the agreement, newest first.
export function AgreementHistory({ deal, viewer, other }: { deal: Deal; viewer: Viewer; other: string }) {
  const { history, version } = deal.agreement
  const who = (userId: number | null) => (userId === (viewer === 'owner' ? deal.owner_id : deal.developer_id) ? 'You' : other)

  const steps: TimelineStep[] = history.map((event, i) => {
    const before = history.slice(0, i).findLast((earlier) => earlier.terms)?.terms
    return {
      icon: icons[event.type],
      title:
        event.type === 'drafted'
          ? 'Reverta drafted the agreement'
          : `${who(event.by)} ${event.type === 'agreed' ? 'agreed to' : 'sent'} version ${event.version}`,
      at: event.at,
      note: event.note,
      detail: event.terms && (
        <>
          {before && <ChangeList changes={agreementChanges(before, event.terms, viewer, other)} />}
          {event.version !== version && (
            <details className="rounded-sm border border-line">
              <summary className="cursor-pointer p-3 text-label text-primary">See version {event.version} in full</summary>
              <div className="border-t border-line p-4">
                <AgreementDetail terms={event.terms} leaseYears={deal.proposal.lease_years} viewer={viewer} other={other} />
              </div>
            </details>
          )}
        </>
      ),
    }
  })
  const ended = endOfTalks(deal, viewer, other)
  if (ended) steps.push({ icon: Undo2, title: `${ended.by} ended the talks`, at: ended.at, note: ended.reason })

  return (
    <section className="flex flex-col gap-4">
      <h3 className="text-h4">History</h3>
      <Timeline steps={steps} />
    </section>
  )
}
