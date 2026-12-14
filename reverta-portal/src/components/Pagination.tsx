import { ChevronLeft, ChevronRight } from 'lucide-react'

export function Pagination({
  page,
  lastPage,
  onChange,
}: {
  page: number
  lastPage: number
  onChange: (page: number) => void
}) {
  if (lastPage <= 1) return null

  return (
    <nav aria-label="Pages" className="flex items-center justify-between gap-4">
      <button type="button" className="rv-btn" disabled={page <= 1} onClick={() => onChange(page - 1)}>
        <ChevronLeft size={20} strokeWidth={1.5} aria-hidden="true" />
        Previous
      </button>
      <span className="text-body-sm text-ink-muted rv-figure">
        Page {page} of {lastPage}
      </span>
      <button type="button" className="rv-btn" disabled={page >= lastPage} onClick={() => onChange(page + 1)}>
        Next
        <ChevronRight size={20} strokeWidth={1.5} aria-hidden="true" />
      </button>
    </nav>
  )
}
