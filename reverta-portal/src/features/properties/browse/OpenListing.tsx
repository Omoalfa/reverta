import { SearchX, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link, useLocation, useParams } from 'react-router'

import { ApiError } from '../../../api/client'
import type { Property } from '../../../api/types'
import { EmptyState } from '../../../components/EmptyState'
import { useProperty } from '../api'

// Loads the listing in the URL for a developer, and says so when it isn't open to them.
export function OpenListing({ skeleton, children }: { skeleton: ReactNode; children: (property: Property, back: string) => ReactNode }) {
  const property = useProperty(Number(useParams().id))
  // Back to the search the developer came from, filters and all.
  const search = (useLocation().state as { search?: string } | null)?.search ?? ''
  const back = `/dev/properties${search}`

  if (property.isPending) return skeleton
  // A failed refresh keeps showing what loaded, unless the listing has since closed.
  const gone = property.error instanceof ApiError && property.error.status < 500
  if (gone || !property.data) {
    return (
      <EmptyState
        icon={gone ? SearchX : WifiOff}
        title={gone ? 'This property isn’t available' : 'The property didn’t load'}
        action={
          gone ? (
            <Link to={back} className="rv-btn">
              Browse properties
            </Link>
          ) : (
            <button type="button" className="rv-btn" onClick={() => property.refetch()}>
              Try again
            </button>
          )
        }
      >
        {gone
          ? 'The owner may have accepted a proposal, or its title may be back under review.'
          : 'Check your connection and try again.'}
      </EmptyState>
    )
  }

  return children(property.data, back)
}
