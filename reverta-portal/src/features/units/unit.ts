import type { RentCycle, Unit } from '../../api/types'
import { formatNaira } from '../../lib/format'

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
