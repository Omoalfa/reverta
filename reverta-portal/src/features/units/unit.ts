import type { PaymentMethod, RentCycle, RentPeriod, Unit } from '../../api/types'
import { formatDay, formatNaira } from '../../lib/format'

export const rentCycles: { value: RentCycle; label: string }[] = [
  { value: 'year', label: 'Per year' },
  { value: 'month', label: 'Per month' },
  { value: 'day', label: 'Per day' },
]

export function formatRent({ rent_kobo, rent_cycle }: Pick<Unit, 'rent_kobo' | 'rent_cycle'>) {
  return rent_kobo === null ? 'No price yet' : `${formatNaira(rent_kobo)} a ${rent_cycle}`
}

// "Shop" and "shop " are one kind of unit, as the server sees it.
export function kindOf(type: string) {
  return type.trim().toLowerCase()
}

// The units of each kind together, in the building's order.
export function byKind(units: Unit[]) {
  const groups = new Map<string, Unit[]>()
  for (const unit of units) groups.set(unit.unit_type, [...(groups.get(unit.unit_type) ?? []), unit])

  return [...groups]
}

export const methods: { value: PaymentMethod; label: string }[] = [
  { value: 'transfer', label: 'Bank transfer' },
  { value: 'cash', label: 'Cash' },
  { value: 'pos', label: 'POS' },
  { value: 'other', label: 'Other' },
]

export const methodLabel = (method: PaymentMethod) => methods.find(({ value }) => value === method)?.label ?? method

// "3 Jan 2026 to 2 Jan 2027": the period's last day is the one before the next begins.
export function formatPeriod({ period_start, period_end }: Pick<RentPeriod, 'period_start' | 'period_end'>) {
  const last = new Date(`${period_end}T00:00`)
  last.setDate(last.getDate() - 1)
  const lastDay = `${last.getFullYear()}-${String(last.getMonth() + 1).padStart(2, '0')}-${String(last.getDate()).padStart(2, '0')}`

  return lastDay === period_start ? formatDay(period_start) : `${formatDay(period_start)} to ${formatDay(lastDay)}`
}
