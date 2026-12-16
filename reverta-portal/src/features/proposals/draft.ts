import type { ProposalTerms } from '../../api/types'

// The proposal as the form edits it: what was typed, with numbers as digits only.
export type Draft = {
  building: 'bungalow' | 'storey' | ''
  floors: string
  units: { id: number; type: string; count: string }[]
  /** Picked from `units` by id, so renaming a kind keeps the pick. Only kinds the owner gets are listed. */
  owner_units: { unit: number; count: string }[]
  development_plan: string
  construction_months: string
  lease_years: string
  upfront_naira: string
  owner_share: string
}

// Keyed as the API keys them, so its errors and the form's own land on the same fields.
export type Errors = Record<string, string[]>

export const maxUnitGroups = 20

export const emptyDraft: Draft = {
  building: '',
  floors: '',
  units: [{ id: 0, type: '', count: '' }],
  owner_units: [],
  development_plan: '',
  construction_months: '',
  lease_years: '',
  upfront_naira: '',
  owner_share: '',
}

// Fills the form with terms that were already sent, to revise them.
export function toDraft(terms: ProposalTerms): Draft {
  return {
    building: terms.floors === 1 ? 'bungalow' : 'storey',
    floors: terms.floors === 1 ? '' : String(terms.floors),
    units: terms.units.map((unit, id) => ({ id, type: unit.type, count: String(unit.count) })),
    owner_units: terms.owner_units.map(({ type, count }) => ({
      unit: terms.units.findIndex((unit) => unit.type.toLowerCase() === type.toLowerCase()),
      count: String(count),
    })),
    development_plan: terms.development_plan,
    construction_months: String(terms.construction_months),
    lease_years: String(terms.lease_years),
    upfront_naira: String(Math.round(terms.upfront_payment_kobo / 100)),
    owner_share: String(terms.owner_share_bps / 100),
  }
}

const number = (text: string) => (text === '' ? undefined : Number(text))

const groups = (rows: { type: string; count: string }[]) =>
  rows.filter((row) => row.type.trim() && Number(row.count)).map((row) => ({ type: row.type.trim(), count: Number(row.count) }))

// What can be read from the draft so far. Once `check` finds nothing wrong, it is complete.
export function toTerms(draft: Draft): Partial<ProposalTerms> {
  const naira = number(draft.upfront_naira)
  const share = number(draft.owner_share)

  return {
    floors: draft.building === 'bungalow' ? 1 : draft.building === 'storey' ? number(draft.floors) : undefined,
    units: groups(draft.units),
    owner_units: groups(draft.owner_units.map(({ unit, count }) => ({ type: draft.units.find(({ id }) => id === unit)?.type ?? '', count }))),
    development_plan: draft.development_plan.trim(),
    construction_months: number(draft.construction_months),
    lease_years: number(draft.lease_years),
    upfront_payment_kobo: naira === undefined ? undefined : naira * 100,
    owner_share_bps: share === undefined || Number.isNaN(share) ? undefined : Math.round(share * 100),
  }
}

// The quick checks before sending. The server repeats them all and has the last word.
export function check(draft: Draft): Errors {
  const terms = toTerms(draft)
  const errors: Errors = {}
  const between = (key: string, value: number | undefined, min: number, max: number, empty: string, outside: string) => {
    if (value === undefined) errors[key] = [empty]
    else if (value < min || value > max) errors[key] = [outside]
  }

  if (!draft.building) errors.building = ['Choose the kind of building.']
  if (draft.building === 'storey') {
    between('floors', terms.floors, 2, 100, 'Enter the number of floors.', 'A storey building has 2 to 100 floors.')
  }

  const seen = new Set<string>()
  draft.units.forEach((unit, i) => {
    const name = unit.type.trim().toLowerCase()
    if (!name) errors[`units.${i}.type`] = ['Name the kind of unit.']
    else if (seen.has(name)) errors[`units.${i}.type`] = ['This is already listed above.']
    seen.add(name)
    between(`units.${i}.count`, number(unit.count), 1, 10_000, 'How many?', 'Enter 1 to 10,000.')
  })
  draft.owner_units.forEach(({ unit, count }, i) => {
    const built = draft.units.find(({ id }) => id === unit)?.count || '0'
    if (Number(count) > Number(built)) errors[`owner_units.${i}.count`] = [`You’re building ${built}.`]
  })

  if (!terms.development_plan) errors.development_plan = ['Describe what you plan to build.']
  between('construction_months', terms.construction_months, 1, 120, 'Enter how long construction takes.', 'Construction can take 1 to 120 months.')
  between('lease_years', terms.lease_years, 1, 99, 'Enter the length of the lease.', 'A lease runs for 1 to 99 years.')
  if (!errors.construction_months && !errors.lease_years && terms.construction_months! >= terms.lease_years! * 12) {
    errors.construction_months = ['Construction must finish before the lease ends.']
  }
  between('upfront_payment_kobo', terms.upfront_payment_kobo, 0, 1e13, 'Enter an amount, or 0 for none.', 'Enter at most ₦100,000,000,000.')
  between('owner_share_bps', terms.owner_share_bps, 0, 10_000, 'Enter a percentage, or 0 for none.', 'Enter 0% to 100%.')

  return errors
}
