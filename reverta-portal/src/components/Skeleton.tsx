// A placeholder block shown while data loads. Hidden from screen readers; the region says it's busy instead.
export function Skeleton({ className = '' }: { className?: string }) {
  return <div aria-hidden="true" className={`animate-pulse rounded-sm bg-line ${className}`} />
}
