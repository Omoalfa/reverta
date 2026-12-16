import { ArrowRight } from 'lucide-react'

// One difference between two versions. Without `from` it was added, without `to` it was removed, and with neither
// it was rewritten.
export type Change = { name: string; from?: string; to?: string }

export function ChangeList({ changes }: { changes: Change[] }) {
  return (
    <div className="flex flex-col gap-2 rounded-sm border border-line p-3 text-body-sm">
      <p className="text-label">What changed</p>
      {changes.length === 0 && <p className="text-ink-muted">Nothing yet.</p>}
      <dl className="flex flex-col gap-2">
        {changes.map(({ name, from, to }) => (
          <div key={name} className="flex flex-col">
            <dt className="text-ink-muted wrap-anywhere">{name}</dt>
            <dd className="flex flex-wrap items-center gap-x-2 wrap-anywhere rv-figure">
              {from && to ? (
                <>
                  <span className="sr-only">From</span>
                  <del className="text-ink-muted">{from}</del>
                  <ArrowRight size={16} strokeWidth={1.5} aria-hidden="true" className="text-ink-muted" />
                  <span className="sr-only">to</span>
                  <ins className="text-label no-underline">{to}</ins>
                </>
              ) : to ? (
                <span>
                  Added: <ins className="text-label no-underline">{to}</ins>
                </span>
              ) : from ? (
                'Removed'
              ) : (
                'Rewritten'
              )}
            </dd>
          </div>
        ))}
      </dl>
    </div>
  )
}
