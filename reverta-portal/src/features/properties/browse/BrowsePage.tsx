import { Search, ShieldCheck, SlidersHorizontal, X } from 'lucide-react'
import { useState } from 'react'

import { EmptyState } from '../../../components/EmptyState'
import { Pagination } from '../../../components/Pagination'
import { Sheet } from '../../../components/Sheet'
import { Skeleton } from '../../../components/Skeleton'
import { plural } from '../../../lib/format'
import { useBrowseProperties } from '../api'
import { FilterFields } from './FilterFields'
import { activeFilters, noFilters, useFilters } from './filters'
import { ListingCard } from './ListingCard'

export function BrowsePage() {
  const { filters, page, setFilters, setPage, query } = useFilters()
  const [sheetOpen, setSheetOpen] = useState(false)
  const properties = useBrowseProperties(query)

  const chips = activeFilters(filters)
  const clearAll = () => setFilters(noFilters)
  const count = properties.data && plural(properties.data.total, 'property', 'properties')

  return (
    <div className="grid gap-8 md:grid-cols-[240px_1fr]">
      <aside aria-label="Filters" className="hidden md:block">
        <div className="sticky top-22 max-h-[calc(100svh-7rem)] overflow-y-auto rounded-md border border-line bg-surface p-5">
          <FilterFields filters={filters} onChange={setFilters} />
        </div>
      </aside>

      <section aria-label="Results" className="flex min-w-0 flex-col gap-5">
        <div className="flex flex-col gap-3">
          <div className="flex min-h-10 items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <p role="status" className="text-label rv-figure">
                {count ?? (properties.isError ? '' : 'Searching…')}
              </p>
              <p className="flex items-center gap-1 text-body-sm text-ink-muted">
                <ShieldCheck size={16} strokeWidth={1.5} aria-hidden="true" className="text-success" />
                All titles verified
              </p>
            </div>
            <button type="button" className="rv-btn min-h-11 shrink-0 md:hidden" onClick={() => setSheetOpen(true)}>
              <SlidersHorizontal size={20} strokeWidth={1.5} aria-hidden="true" />
              Filters
              {chips.length > 0 && (
                <span className="flex size-5 items-center justify-center rounded-pill bg-primary text-caption text-on-primary rv-figure">
                  {chips.length}
                  <span className="sr-only"> active</span>
                </span>
              )}
            </button>
          </div>

          {chips.length > 0 && (
            <ul aria-label="Active filters" className="flex flex-wrap items-center gap-2">
              {chips.map((chip) => (
                <li key={chip.text} className="max-w-full">
                  <button
                    type="button"
                    onClick={() => setFilters(chip.clear)}
                    aria-label={`Remove filter: ${chip.text}`}
                    className="flex min-h-9 max-w-full items-center gap-1.5 rounded-pill bg-primary-soft pr-2.5 pl-3.5 text-label text-primary hover:underline"
                  >
                    <span className="truncate">{chip.text}</span>
                    <X size={16} strokeWidth={1.5} aria-hidden="true" className="shrink-0" />
                  </button>
                </li>
              ))}
              <li>
                <button type="button" onClick={clearAll} className="min-h-9 px-2 text-label text-ink-muted hover:text-ink">
                  Clear all
                </button>
              </li>
            </ul>
          )}
        </div>

        <Results properties={properties} page={page} filtered={chips.length > 0} onClear={clearAll} onPage={setPage} />
      </section>

      <Sheet
        title="Filters"
        open={sheetOpen}
        onClose={() => setSheetOpen(false)}
        footer={
          <div className="flex gap-3">
            {chips.length > 0 && (
              <button type="button" className="rv-btn h-11 justify-center" onClick={clearAll}>
                Clear all
              </button>
            )}
            <button type="button" className="rv-btn rv-btn-primary h-11 flex-1 justify-center" onClick={() => setSheetOpen(false)}>
              {count ? `Show ${count}` : 'Show results'}
            </button>
          </div>
        }
      >
        <FilterFields filters={filters} onChange={setFilters} />
      </Sheet>
    </div>
  )
}

function Results({
  properties,
  page,
  filtered,
  onClear,
  onPage,
}: {
  properties: ReturnType<typeof useBrowseProperties>
  page: number
  filtered: boolean
  onClear: () => void
  onPage: (page: number) => void
}) {
  if (properties.isPending) return <ResultsSkeleton />
  if (properties.isError) {
    return (
      <div role="alert" className="flex flex-wrap items-center justify-between gap-3 rounded-sm bg-danger-soft p-4 text-body-sm text-danger">
        The properties didn’t load. Check your connection and try again.
        <button type="button" className="rv-btn" onClick={() => properties.refetch()}>
          Try again
        </button>
      </div>
    )
  }

  const { data, total, last_page } = properties.data
  if (total === 0) {
    return filtered ? (
      <EmptyState
        icon={Search}
        title="No properties match"
        action={
          <button type="button" className="rv-btn" onClick={onClear}>
            Clear all filters
          </button>
        }
      >
        Try a wider plot size, a different state, or fewer filters.
      </EmptyState>
    ) : (
      <EmptyState icon={Search} title="No properties yet">
        Listings appear here as soon as Reverta verifies their titles. Check back soon.
      </EmptyState>
    )
  }
  if (data.length === 0) {
    return (
      <EmptyState
        icon={Search}
        title="That page is empty"
        action={
          <button type="button" className="rv-btn" onClick={() => onPage(1)}>
            Go to the first page
          </button>
        }
      >
        There are fewer results than there were.
      </EmptyState>
    )
  }

  return (
    <>
      {/* The last results stay up, dimmed, while the next ones load. */}
      <ul
        aria-busy={properties.isPlaceholderData}
        className={`grid gap-4 transition-opacity sm:grid-cols-2 ${properties.isPlaceholderData ? 'opacity-60' : ''}`}
      >
        {data.map((property) => (
          <li key={property.id} className="flex min-w-0">
            <ListingCard property={property} />
          </li>
        ))}
      </ul>
      <Pagination page={page} lastPage={last_page} onChange={onPage} />
    </>
  )
}

function ResultsSkeleton() {
  return (
    <div role="status" aria-label="Loading properties" className="grid gap-4 sm:grid-cols-2">
      {Array.from({ length: 4 }, (_, i) => (
        <div key={i} className="flex flex-col overflow-hidden rounded-md border border-line bg-surface">
          <Skeleton className="aspect-[16/10] rounded-none" />
          <div className="flex flex-col gap-3 p-5">
            <Skeleton className="h-6 w-3/4" />
            <Skeleton className="h-4 w-1/2" />
            <Skeleton className="h-4 w-2/3" />
            <Skeleton className="h-10 w-full" />
          </div>
        </div>
      ))}
    </div>
  )
}
