import { useCallback, useMemo } from 'react'
import { useSearchParams } from 'react-router'

import { formatNumber, label } from '../../../lib/format'

// The filters live in the URL, so a search can be bookmarked or shared and survives a refresh.
// The names are the API's own query parameters.
const keys = ['q', 'state', 'city', 'development_type', 'intended_use', 'min_sqm', 'max_sqm'] as const

export type Filters = Record<(typeof keys)[number], string>

export const noFilters = Object.fromEntries(keys.map((key) => [key, ''])) as Filters

export function useFilters() {
  const [params, setParams] = useSearchParams()

  const filters = useMemo(
    () => Object.fromEntries(keys.map((key) => [key, params.get(key) ?? ''])) as Filters,
    [params],
  )
  const page = Math.max(1, Number.parseInt(params.get('page') ?? '', 10) || 1)

  // Changing a filter goes back to the first page, and replaces history so Back leaves the search.
  const setFilters = useCallback(
    (change: Partial<Filters>) => setParams(toParams({ ...filters, ...change }), { replace: true, preventScrollReset: true }),
    [filters, setParams],
  )
  const setPage = (next: number) => {
    setParams(toParams(filters, next))
    window.scrollTo({ top: 0 })
  }

  return { filters, page, setFilters, setPage, query: toParams(filters, page).toString() }
}

function toParams(filters: Filters, page = 1) {
  const params = new URLSearchParams()
  for (const key of keys) if (filters[key]) params.set(key, filters[key])
  if (page > 1) params.set('page', String(page))
  return params
}

export type Chip = { text: string; clear: Partial<Filters> }

// What is being filtered on, in words, each with the change that removes it.
export function activeFilters(filters: Filters): Chip[] {
  const chips: Chip[] = []
  if (filters.q) chips.push({ text: `“${filters.q}”`, clear: { q: '' } })
  if (filters.state) chips.push({ text: filters.state, clear: { state: '' } })
  if (filters.city) chips.push({ text: filters.city, clear: { city: '' } })
  if (filters.development_type) chips.push({ text: label(filters.development_type), clear: { development_type: '' } })
  if (filters.intended_use) chips.push({ text: label(filters.intended_use), clear: { intended_use: '' } })

  const [min, max] = [filters.min_sqm, filters.max_sqm].map((value) => formatNumber(Number(value)))
  if (filters.min_sqm && filters.max_sqm) chips.push({ text: `${min} to ${max} m²`, clear: { min_sqm: '', max_sqm: '' } })
  else if (filters.min_sqm) chips.push({ text: `${min} m² or more`, clear: { min_sqm: '' } })
  else if (filters.max_sqm) chips.push({ text: `Up to ${max} m²`, clear: { max_sqm: '' } })

  return chips
}
