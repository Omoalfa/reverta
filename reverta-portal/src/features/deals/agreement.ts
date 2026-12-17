import type { AgreementTerms, Deal, Milestone, Party } from '../../api/types'
import type { Change } from '../../components/ChangeList'
import { formatDay } from '../../lib/format'
import type { Viewer } from '../proposals/proposal'

// Where the agreement stands for the person reading it.
export type Stage = 'ended' | 'signed' | 'undated' | 'mine' | 'theirs' | 'settled'

export function stageOf({ status, agreement }: Deal, viewer: Viewer): Stage {
  if (status === 'cancelled') return 'ended'
  if (status !== 'agreement') return 'signed'
  if (!agreement.commencement_date) return 'undated'
  const { owner_agreed_at, developer_agreed_at } = agreement
  if (owner_agreed_at && developer_agreed_at) return 'settled'

  return (viewer === 'owner' ? owner_agreed_at : developer_agreed_at) ? 'theirs' : 'mine'
}

// The day `months` after another, as the server counts it: the 31st becomes the last day of a shorter month.
export function addMonths(day: string, months: number) {
  const [year, month, date] = day.split('-').map(Number)
  const last = new Date(Date.UTC(year, month + months, 0)).getUTCDate()

  return new Date(Date.UTC(year, month - 1 + months, Math.min(date, last))).toISOString().slice(0, 10)
}

// The last day of a lease: 20 years from 31 March 2027 end on 30 March 2047.
export function leaseEnd(start: string, years: number) {
  const day = new Date(addMonths(start, years * 12))
  day.setUTCDate(day.getUTCDate() - 1)

  return day.toISOString().slice(0, 10)
}

export function partyName(party: Party, viewer: Viewer, other: string) {
  if (party === 'both') return 'Both of you'
  return party === viewer ? 'You' : other
}

// The terms that differ. Milestones and responsibilities are matched by name, so a reworded one shows as one
// removed and one added.
export function agreementChanges(before: AgreementTerms, after: AgreementTerms, viewer: Viewer, other: string): Change[] {
  const changes: Change[] = []
  if (before.commencement_date !== after.commencement_date) {
    const day = (date: string | null) => (date ? formatDay(date) : undefined)
    changes.push({ name: 'Commencement date', from: day(before.commencement_date), to: day(after.commencement_date) })
  }

  const compare = (from: Map<string, string>, to: Map<string, string>) => {
    for (const [name, value] of from) if (to.get(name) !== value) changes.push({ name, from: value, to: to.get(name) })
    for (const [name, value] of to) if (!from.has(name)) changes.push({ name, to: value })
  }
  const months = ({ milestones }: AgreementTerms) => new Map(milestones.map(({ name, month }) => [name, `Month ${month}`]))
  const parties = ({ responsibilities }: AgreementTerms) =>
    new Map(responsibilities.map(({ task, party }) => [task, partyName(party, viewer, other)]))
  compare(months(before), months(after))
  compare(parties(before), parties(after))

  return changes
}

// Late means not yet submitted once its day is over.
export function isOverdue({ status, due_date }: Milestone) {
  return status === 'pending' && new Date(`${due_date}T23:59:59`) < new Date()
}

export function isPast(iso: string | null) {
  return iso !== null && new Date(iso) <= new Date()
}

// Signing waits until both agree and any upfront payment is safely in escrow.
export function isReadyToSign({ status, agreement, escrow, proposal }: Deal) {
  if (status !== 'agreement' || !agreement.owner_agreed_at || !agreement.developer_agreed_at) return false

  return proposal.upfront_payment_kobo === 0 || (escrow?.status === 'held' && !escrow.disputed_at)
}

// The owner may end talks at any time, and the developer too until their money is in escrow. Then they wait for the owner's
// deadline, and can't end them at all once the owner has confirmed the signing. A dispute stops both, since nobody can say whose money it is.
export function canEndTalks({ agreement, escrow }: Deal, viewer: Viewer) {
  if (escrow?.status !== 'held') return true
  if (escrow.disputed_at) return false

  return viewer === 'owner' || (!agreement.owner_signed_at && isPast(escrow.held_until))
}

// Ending talks closes the proposal: turned down if the owner ended them, withdrawn if the developer did.
export function endOfTalks(deal: Deal, viewer: Viewer, other: string) {
  const last = deal.proposal.history.at(-1)
  if (deal.status !== 'cancelled' || !last) return undefined
  const side: Viewer = last.type === 'rejected' ? 'owner' : 'developer'

  return { by: side === viewer ? 'You' : other, at: last.at, reason: last.note }
}
