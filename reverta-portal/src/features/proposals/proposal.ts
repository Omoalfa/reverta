import type { Proposal, ProposalTerms, UnitGroup } from '../../api/types'
import { formatFloors, formatNaira, formatNumber, formatShare, plural } from '../../lib/format'

// Which side of the proposal is reading.
export type Viewer = 'owner' | 'developer'

// Where the developer's proposal pages lead back to.
export const myProposals = { to: '/dev/proposals', label: 'My proposals' }

export function isOpen(proposal: Proposal) {
  return proposal.status === 'pending' || proposal.status === 'changes_requested'
}

// When the current version went to the owner.
export function sentAt(proposal: Proposal) {
  return proposal.history.findLast((event) => event.terms)?.at ?? proposal.created_at
}

// What the owner has said about the current version, oldest first.
export function notesOnCurrent(proposal: Proposal) {
  return proposal.history.filter((event) => event.type === 'changes_requested' && event.version === proposal.version)
}

// Roughly when the property comes back: the lease covers construction, and its real start is agreed later.
export function handoverYear(from: Date, years?: number) {
  return years ? from.getFullYear() + years : undefined
}

// What's left of the lease to let the building in once it's built: "23 years, 6 months".
export function rentPeriod(years?: number, constructionMonths?: number) {
  if (!years || !constructionMonths) return undefined
  const left = years * 12 - constructionMonths
  if (left <= 0) return undefined
  const [wholeYears, months] = [Math.floor(left / 12), left % 12]

  return [wholeYears && plural(wholeYears, 'year'), months && plural(months, 'month')].filter(Boolean).join(', ')
}

export function unitTotal(units: UnitGroup[]) {
  return units.reduce((sum, unit) => sum + unit.count, 0)
}

// How many of one kind are in a list of units.
export function countOf(units: UnitGroup[], type: string) {
  return units.find((unit) => unit.type.toLowerCase() === type.toLowerCase())?.count ?? 0
}

export function listUnits(units: UnitGroup[]) {
  return units.map(({ count, type }) => `${formatNumber(count)} × ${type}`).join(', ') || 'None'
}

// What the owner gets while the lease runs: "4 units", "30% of rent", or "4 units and 30% of rent". Undefined
// when the upfront payment is the whole offer.
export function ownerReturn({ owner_units, owner_share_bps }: Pick<ProposalTerms, 'owner_units' | 'owner_share_bps'>) {
  const units = unitTotal(owner_units)

  return [units && plural(units, 'unit'), owner_share_bps && `${formatShare(owner_share_bps)} of rent`].filter(Boolean).join(' and ') || undefined
}

export type Change = { name: string; from?: string; to?: string }

// The terms that differ, in words. Terms still missing from a half-filled form are left out. A changed plan is
// named without its text, which is too long to set side by side.
export function changesBetween(before: ProposalTerms, after: Partial<ProposalTerms>): Change[] {
  const changes: Change[] = []
  const compare = <K extends keyof ProposalTerms>(name: string, key: K, write: (value: ProposalTerms[K]) => string) => {
    const value = after[key]
    if (value === undefined) return
    const [from, to] = [write(before[key]), write(value as ProposalTerms[K])]
    if (from !== to) changes.push({ name, from, to })
  }

  compare('Upfront payment', 'upfront_payment_kobo', formatNaira)
  compare('Owner’s share of rent', 'owner_share_bps', formatShare)
  compare('Lease', 'lease_years', (years) => plural(years, 'year'))
  compare('Construction', 'construction_months', (months) => plural(months, 'month'))
  compare('Building', 'floors', formatFloors)
  compare('Units', 'units', listUnits)
  compare('Owner’s units', 'owner_units', listUnits)
  if (after.development_plan !== undefined && after.development_plan !== before.development_plan) {
    changes.push({ name: 'Development plan' })
  }

  return changes
}
