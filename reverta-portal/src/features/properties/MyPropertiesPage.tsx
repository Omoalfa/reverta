import { Building2, CircleCheck, Plus, X } from 'lucide-react'
import { useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'

import { EmptyState } from '../../components/EmptyState'
import { Pagination } from '../../components/Pagination'
import { Skeleton } from '../../components/Skeleton'
import { plural } from '../../lib/format'
import { useMyProperties } from './api'
import { PropertyCard } from './PropertyCard'

export function MyPropertiesPage() {
  const [page, setPage] = useState(1)
  const properties = useMyProperties(page)

  if (properties.isPending) return <PropertiesSkeleton />
  if (properties.isError) {
    return (
      <p role="alert" className="rounded-sm bg-danger-soft p-4 text-body-sm text-danger">
        Your properties didn’t load. Check your connection and refresh the page.
      </p>
    )
  }

  const { data, total, current_page, last_page } = properties.data
  if (data.length === 0) {
    return (
      <EmptyState icon={Building2} title="No properties yet" action={<ListButton />}>
        List bare land or a building you want developed. Reverta checks the title first, and verified listings show
        first in developer searches.
      </EmptyState>
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <SavedNotice />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-body-sm text-ink-muted rv-figure">{plural(total, 'property', 'properties')}</p>
        <ListButton />
      </div>

      <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {data.map((property) => (
          <li key={property.id} className="flex">
            <PropertyCard property={property} />
          </li>
        ))}
      </ul>

      <Pagination page={current_page} lastPage={last_page} onChange={setPage} />
    </div>
  )
}

function ListButton() {
  return (
    <Link to="/owner/properties/new" className="rv-btn rv-btn-primary">
      <Plus size={20} strokeWidth={1.5} aria-hidden="true" />
      List a property
    </Link>
  )
}

// After the listing form: says what was saved and what Reverta does next. Dismissing clears it from history.
function SavedNotice() {
  const location = useLocation()
  const navigate = useNavigate()
  const state = location.state as { saved?: string; created?: boolean } | null
  if (!state?.saved) return null

  return (
    <div role="status" className="flex items-start gap-3 rounded-md border border-success/30 bg-success-soft p-4">
      <CircleCheck size={20} strokeWidth={1.5} aria-hidden="true" className="mt-0.5 shrink-0 text-success" />
      <p className="flex-1 text-body-sm text-ink">
        <span className="text-label">{state.created ? `${state.saved} is listed.` : `${state.saved} is saved.`}</span>{' '}
        {state.created
          ? 'Reverta will check the title and tell you when developers can see it.'
          : 'Your changes are live.'}
      </p>
      <button
        type="button"
        onClick={() => navigate('.', { replace: true, state: null })}
        aria-label="Dismiss"
        className="-m-2 flex size-10 shrink-0 items-center justify-center rounded-sm text-ink-muted hover:text-ink"
      >
        <X size={20} strokeWidth={1.5} aria-hidden="true" />
      </button>
    </div>
  )
}

function PropertiesSkeleton() {
  return (
    <div role="status" aria-label="Loading your properties" className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className="flex flex-col overflow-hidden rounded-md border border-line bg-surface">
          <Skeleton className="aspect-[16/10] rounded-none" />
          <div className="flex flex-col gap-3 p-5">
            <Skeleton className="h-6 w-3/4" />
            <Skeleton className="h-4 w-1/2" />
            <Skeleton className="h-4 w-2/3" />
          </div>
        </div>
      ))}
    </div>
  )
}
